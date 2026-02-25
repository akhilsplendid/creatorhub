package services

import (
	"context"
	"fmt"
	"time"

	"github.com/akhilsplendid/creatorhub/content-service/internal/cache"
	"github.com/akhilsplendid/creatorhub/content-service/internal/models"
	"github.com/gocql/gocql"
	"go.uber.org/zap"
)

// ContentService handles content operations with three-tier caching
type ContentService struct {
	session *gocql.Session
	cache   *cache.ThreeTierCache
	logger  *zap.Logger
}

// NewContentService creates a new content service instance
func NewContentService(session *gocql.Session, cache *cache.ThreeTierCache, logger *zap.Logger) *ContentService {
	return &ContentService{
		session: session,
		cache:   cache,
		logger:  logger,
	}
}

// CreateContent creates new content
func (s *ContentService) CreateContent(ctx context.Context, userID gocql.UUID, req *models.CreateContentRequest) (*models.Content, error) {
	content := &models.Content{
		UserID:      userID,
		ContentID:   gocql.TimeUUID(),
		Platform:    req.Platform,
		ContentType: req.ContentType,
		Title:       req.Title,
		Body:        req.Body,
		MediaURLs:   req.MediaURLs,
		Tags:        req.Tags,
		Status:      models.StatusDraft,
		ScheduledAt: req.ScheduledAt,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
		Metadata:    req.Metadata,
	}

	// If scheduled_at is set, mark as scheduled
	if content.ScheduledAt != nil && content.ScheduledAt.After(time.Now()) {
		content.Status = models.StatusScheduled
	}

	// Insert into Cassandra
	query := `INSERT INTO content (
		user_id, content_id, platform, content_type, title, body,
		media_urls, tags, status, scheduled_at, created_at, updated_at, metadata
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

	err := s.session.Query(query,
		content.UserID, content.ContentID, content.Platform, content.ContentType,
		content.Title, content.Body, content.MediaURLs, content.Tags,
		content.Status, content.ScheduledAt, content.CreatedAt, content.UpdatedAt,
		content.Metadata,
	).WithContext(ctx).Exec()

	if err != nil {
		return nil, fmt.Errorf("failed to insert content: %w", err)
	}

	// Invalidate user content list cache
	go s.cache.InvalidateUser(context.Background(), userID.String())

	s.logger.Info("Content created",
		zap.String("user_id", userID.String()),
		zap.String("content_id", content.ContentID.String()),
	)

	return content, nil
}

// GetContent retrieves content by ID with caching
func (s *ContentService) GetContent(ctx context.Context, userID, contentID gocql.UUID) (*models.Content, error) {
	cacheKey := cache.CacheKey(userID.String(), contentID.String())

	var content models.Content

	// Try cache first, fallback to Cassandra
	err := s.cache.Get(ctx, cacheKey, &content, func() (interface{}, error) {
		return s.getContentFromDB(ctx, userID, contentID)
	})

	if err != nil {
		return nil, err
	}

	return &content, nil
}

// getContentFromDB fetches content from Cassandra (L3)
func (s *ContentService) getContentFromDB(ctx context.Context, userID, contentID gocql.UUID) (*models.Content, error) {
	var content models.Content

	query := `SELECT user_id, content_id, platform, content_type, title, body,
		media_urls, tags, status, scheduled_at, published_at, created_at, updated_at, metadata
		FROM content WHERE user_id = ? AND content_id = ?`

	err := s.session.Query(query, userID, contentID).
		WithContext(ctx).
		Scan(
			&content.UserID, &content.ContentID, &content.Platform, &content.ContentType,
			&content.Title, &content.Body, &content.MediaURLs, &content.Tags,
			&content.Status, &content.ScheduledAt, &content.PublishedAt,
			&content.CreatedAt, &content.UpdatedAt, &content.Metadata,
		)

	if err == gocql.ErrNotFound {
		return nil, fmt.Errorf("content not found")
	}

	if err != nil {
		return nil, fmt.Errorf("failed to fetch content: %w", err)
	}

	return &content, nil
}

// ListContent lists content for a user with pagination
func (s *ContentService) ListContent(ctx context.Context, filter *models.ContentFilter) (*models.ContentList, error) {
	var content []models.Content

	query := s.session.Query(`SELECT user_id, content_id, platform, content_type,
		title, body, media_urls, tags, status, scheduled_at, published_at,
		created_at, updated_at, metadata FROM content WHERE user_id = ?`, filter.UserID).
		WithContext(ctx).
		PageSize(filter.Limit)

	// Set page state for pagination
	if filter.PageState != nil {
		query = query.PageState(filter.PageState)
	}

	iter := query.Iter()

	var c models.Content
	for iter.Scan(&c.UserID, &c.ContentID, &c.Platform, &c.ContentType,
		&c.Title, &c.Body, &c.MediaURLs, &c.Tags, &c.Status,
		&c.ScheduledAt, &c.PublishedAt, &c.CreatedAt, &c.UpdatedAt, &c.Metadata) {

		// Apply platform filter
		if filter.Platform != nil && c.Platform != *filter.Platform {
			continue
		}

		// Apply status filter
		if filter.Status != nil && c.Status != *filter.Status {
			continue
		}

		content = append(content, c)
	}

	if err := iter.Close(); err != nil {
		return nil, fmt.Errorf("query iteration failed: %w", err)
	}

	pageState := iter.PageState()

	return &models.ContentList{
		Content:   content,
		PageState: pageState,
		HasMore:   len(pageState) > 0,
	}, nil
}

// UpdateContent updates existing content
func (s *ContentService) UpdateContent(ctx context.Context, userID, contentID gocql.UUID, req *models.UpdateContentRequest) error {
	// Build dynamic update query
	updates := []string{}
	values := []interface{}{}

	if req.Title != nil {
		updates = append(updates, "title = ?")
		values = append(values, *req.Title)
	}

	if req.Body != nil {
		updates = append(updates, "body = ?")
		values = append(values, *req.Body)
	}

	if req.MediaURLs != nil {
		updates = append(updates, "media_urls = ?")
		values = append(values, *req.MediaURLs)
	}

	if req.Tags != nil {
		updates = append(updates, "tags = ?")
		values = append(values, *req.Tags)
	}

	if req.Status != nil {
		updates = append(updates, "status = ?")
		values = append(values, *req.Status)
	}

	if req.ScheduledAt != nil {
		updates = append(updates, "scheduled_at = ?")
		values = append(values, *req.ScheduledAt)
	}

	if req.Metadata != nil {
		updates = append(updates, "metadata = ?")
		values = append(values, *req.Metadata)
	}

	if len(updates) == 0 {
		return fmt.Errorf("no fields to update")
	}

	// Always update updated_at
	updates = append(updates, "updated_at = ?")
	values = append(values, time.Now())

	// Add WHERE clause values
	values = append(values, userID, contentID)

	query := fmt.Sprintf("UPDATE content SET %s WHERE user_id = ? AND content_id = ?",
		joinStrings(updates, ", "))

	err := s.session.Query(query, values...).WithContext(ctx).Exec()
	if err != nil {
		return fmt.Errorf("failed to update content: %w", err)
	}

	// Invalidate cache
	go s.cache.InvalidateContent(context.Background(), userID.String(), contentID.String())

	s.logger.Info("Content updated",
		zap.String("user_id", userID.String()),
		zap.String("content_id", contentID.String()),
	)

	return nil
}

// DeleteContent deletes content
func (s *ContentService) DeleteContent(ctx context.Context, userID, contentID gocql.UUID) error {
	query := `DELETE FROM content WHERE user_id = ? AND content_id = ?`

	err := s.session.Query(query, userID, contentID).WithContext(ctx).Exec()
	if err != nil {
		return fmt.Errorf("failed to delete content: %w", err)
	}

	// Invalidate cache
	go s.cache.InvalidateContent(context.Background(), userID.String(), contentID.String())

	s.logger.Info("Content deleted",
		zap.String("user_id", userID.String()),
		zap.String("content_id", contentID.String()),
	)

	return nil
}

// GetScheduledContent retrieves content scheduled for a specific time window
func (s *ContentService) GetScheduledContent(ctx context.Context, userID gocql.UUID, from, to time.Time) ([]models.Content, error) {
	var content []models.Content

	query := `SELECT user_id, scheduled_at, content_id, platform, title, status
		FROM content_scheduled
		WHERE user_id = ? AND scheduled_at >= ? AND scheduled_at <= ?`

	iter := s.session.Query(query, userID, from, to).WithContext(ctx).Iter()

	var c models.Content
	for iter.Scan(&c.UserID, &c.ScheduledAt, &c.ContentID, &c.Platform, &c.Title, &c.Status) {
		content = append(content, c)
	}

	if err := iter.Close(); err != nil {
		return nil, fmt.Errorf("failed to fetch scheduled content: %w", err)
	}

	return content, nil
}

// Helper function to join strings
func joinStrings(strs []string, sep string) string {
	result := ""
	for i, s := range strs {
		if i > 0 {
			result += sep
		}
		result += s
	}
	return result
}
