package models

import (
	"time"

	"github.com/gocql/gocql"
)

// ContentStatus represents the publishing status of content
type ContentStatus string

const (
	StatusDraft     ContentStatus = "draft"
	StatusScheduled ContentStatus = "scheduled"
	StatusPublished ContentStatus = "published"
	StatusFailed    ContentStatus = "failed"
)

// Platform represents supported social media platforms
type Platform string

const (
	PlatformYouTube   Platform = "youtube"
	PlatformInstagram Platform = "instagram"
	PlatformTwitter   Platform = "twitter"
	PlatformTikTok    Platform = "tiktok"
	PlatformLinkedIn  Platform = "linkedin"
)

// ContentType represents the type of content
type ContentType string

const (
	TypePost  ContentType = "post"
	TypeVideo ContentType = "video"
	TypeImage ContentType = "image"
	TypeStory ContentType = "story"
)

// Content represents a piece of content in the system
type Content struct {
	UserID      gocql.UUID            `json:"user_id"`
	ContentID   gocql.UUID            `json:"content_id"`
	Platform    Platform              `json:"platform"`
	ContentType ContentType           `json:"content_type"`
	Title       string                `json:"title"`
	Body        string                `json:"body"`
	MediaURLs   []string              `json:"media_urls,omitempty"`
	Tags        []string              `json:"tags,omitempty"`
	Status      ContentStatus         `json:"status"`
	ScheduledAt *time.Time            `json:"scheduled_at,omitempty"`
	PublishedAt *time.Time            `json:"published_at,omitempty"`
	CreatedAt   time.Time             `json:"created_at"`
	UpdatedAt   time.Time             `json:"updated_at"`
	Metadata    map[string]string     `json:"metadata,omitempty"`
}

// CreateContentRequest represents a request to create new content
type CreateContentRequest struct {
	Platform    Platform              `json:"platform" validate:"required"`
	ContentType ContentType           `json:"content_type" validate:"required"`
	Title       string                `json:"title" validate:"required,max=200"`
	Body        string                `json:"body" validate:"required,max=5000"`
	MediaURLs   []string              `json:"media_urls,omitempty"`
	Tags        []string              `json:"tags,omitempty"`
	ScheduledAt *time.Time            `json:"scheduled_at,omitempty"`
	Metadata    map[string]string     `json:"metadata,omitempty"`
}

// UpdateContentRequest represents a request to update existing content
type UpdateContentRequest struct {
	Title       *string               `json:"title,omitempty"`
	Body        *string               `json:"body,omitempty"`
	MediaURLs   *[]string             `json:"media_urls,omitempty"`
	Tags        *[]string             `json:"tags,omitempty"`
	Status      *ContentStatus        `json:"status,omitempty"`
	ScheduledAt *time.Time            `json:"scheduled_at,omitempty"`
	Metadata    *map[string]string    `json:"metadata,omitempty"`
}

// ContentFilter represents query parameters for filtering content
type ContentFilter struct {
	UserID   gocql.UUID     `json:"user_id"`
	Platform *Platform      `json:"platform,omitempty"`
	Status   *ContentStatus `json:"status,omitempty"`
	Limit    int            `json:"limit"`
	PageState []byte        `json:"page_state,omitempty"`
}

// ContentList represents a paginated list of content
type ContentList struct {
	Content   []Content `json:"content"`
	PageState []byte    `json:"page_state,omitempty"`
	HasMore   bool      `json:"has_more"`
}

// ContentAnalytics represents analytics for a piece of content
type ContentAnalytics struct {
	ContentID  gocql.UUID `json:"content_id"`
	Views      int64      `json:"views"`
	Likes      int64      `json:"likes"`
	Shares     int64      `json:"shares"`
	Comments   int64      `json:"comments"`
	UpdatedAt  time.Time  `json:"updated_at"`
}

// UserContentSummary represents aggregated content stats for a user
type UserContentSummary struct {
	UserID         gocql.UUID `json:"user_id"`
	Platform       Platform   `json:"platform"`
	TotalPosts     int64      `json:"total_posts"`
	TotalScheduled int64      `json:"total_scheduled"`
	TotalPublished int64      `json:"total_published"`
	LastPostAt     *time.Time `json:"last_post_at,omitempty"`
}
