# CreatorHub Agent Skills

This directory contains agent skills for developing CreatorHub using VS Code with GitHub Copilot or Claude.

## What are Agent Skills?

Agent skills are markdown files that provide context-aware guidance to AI coding assistants. Unlike custom instructions (which load every time), skills are only loaded when relevant to your current task.

**Benefits:**
- 📦 **Selective Context**: Only loads when needed, saving context window
- 🎯 **Specific Guidance**: Detailed workflows for complex tasks
- 📚 **Reusable**: Share across projects and team members
- 🚀 **Performance**: Less context pollution = better AI responses

## Available Skills

### 1. Golang Microservice Development
**File**: `golang-service/skill.md`
**Use When**: Building Gateway, Content, or AI services in Golang

**Provides**:
- Project structure patterns
- Redis integration patterns
- JWT authentication middleware
- Rate limiting implementation
- Error handling best practices
- Docker configuration
- Performance targets

**Example Usage**:
```
"Create a new Golang service for the API gateway with Redis session management"
```

---

### 2. Three-Tier Caching Architecture
**File**: `cassandra-redis-caching/skill.md`
**Use When**: Implementing Content Service caching layer

**Provides**:
- Cache-aside pattern (Redis → Memcached → Cassandra)
- Cache invalidation strategies
- Cassandra schema design
- Performance optimization
- Cache stampede prevention
- Multi-region replication

**Example Usage**:
```
"Implement the three-tier caching for content retrieval with 95% hit rate"
```

---

### 3. Java Netty High-Performance Analytics
**File**: `java-netty-analytics/skill.md`
**Use When**: Building Analytics Service with Java + Netty + Kafka

**Provides**:
- Netty HTTP server setup
- Kafka producer/consumer configuration
- WebSocket real-time updates
- JVM performance tuning
- Multithreading patterns
- Load testing strategies

**Example Usage**:
```
"Build a Netty server that processes 100K+ Kafka events per second"
```

## How to Use with VS Code

### Setup (VS Code Insiders Required)

1. **Install VS Code Insiders**
   ```bash
   # Download from: https://code.visualstudio.com/insiders/
   ```

2. **Enable Agent Skills**
   - Open Settings (Ctrl/Cmd + ,)
   - Search for "Use Agent Skills"
   - Check the box ✅

3. **Verify Skills are Loaded**
   - Ask Copilot: "What skills do you have available?"
   - Should list: golang-service, cassandra-redis-caching, java-netty-analytics

### Using Skills

**Explicit Invocation:**
```
"Use the Golang service skill to create the API gateway"
```

**Implicit Invocation** (AI decides when to use):
```
"Create a new Golang microservice for user authentication"
→ AI automatically loads golang-service skill
```

**Check Which Skill Was Used:**
- Open Command Palette (Ctrl/Cmd + Shift + P)
- Run: "Developer: Show Logs"
- Select "GitHub Copilot"
- Look for "skills" section in chat debug log

## How to Use with GitHub Copilot CLI

### Setup

1. **Install Copilot CLI**
   ```bash
   npm install -g @github/copilot
   ```

2. **Skills Location**
   - Personal skills: `~/.copilot/copilot-skills/`
   - Project skills: `.github/skills/` (this directory)

3. **List Available Skills**
   ```bash
   copilot --skills list
   ```

### Example Session

```bash
$ copilot

> Create a Golang API gateway with JWT auth and Redis session storage

[Using skill: golang-service]
I'll help you create a Golang API gateway following the CreatorHub patterns...

```

## How to Use with Claude Projects

### Setup

1. **Add Skills to Claude Project**
   - Create new Claude project for CreatorHub
   - Add each `skill.md` file to project knowledge
   - Or copy skills to `~/claude-skills/` directory

2. **Use Skills**
   ```
   "Use the three-tier caching skill to implement content storage"
   ```

## Creating New Skills

### Skill Template

```markdown
---
name: "Skill Name"
description: "Use this skill when [specific scenario]. Provides [what it offers]."
---

# Skill Name

## When to Use
- Specific scenario 1
- Specific scenario 2

## Mandatory Patterns

[Code examples and guidelines]

## Performance Targets

[Specific metrics]

## Common Mistakes to Avoid

[Anti-patterns]

## Checklist

- [ ] Item 1
- [ ] Item 2
```

### Best Practices for Skill Descriptions

**✅ Good Description:**
```
"Use this skill when implementing Cassandra schemas for multi-tenant data.
Provides replication strategies, partition key design, and query optimization."
```

**❌ Bad Description:**
```
"Database stuff"
```

**Tips:**
- Be specific about WHEN to use the skill
- Clearly state WHAT it provides
- Use keywords that match common tasks

## Skill vs Custom Instructions

| Feature | Custom Instructions | Agent Skills |
|---------|-------------------|--------------|
| **Loaded** | Every request | Only when relevant |
| **Best For** | General coding style | Specific workflows/tools |
| **Context** | Always consuming | Selective |
| **Scope** | Global or repo-wide | Task-specific |

**Example Split:**

**Custom Instructions (General):**
- Code formatting (2 spaces, no semicolons)
- Error handling style
- Commit message format

**Skills (Specific):**
- How to use Cassandra for this project
- Netty server configuration
- Three-tier caching implementation

## Troubleshooting

### Skills Not Loading

1. **Check VS Code version**
   - Must use VS Code Insiders (not stable)
   - Update to latest version

2. **Verify setting**
   - Settings → "Use Agent Skills" must be checked

3. **Check file location**
   - Skills must be in `.github/skills/` or `~/.config/Code/User/copilot-skills/`

### Skills Not Being Used

1. **Improve description**
   - Make it more specific
   - Add relevant keywords

2. **Be explicit**
   - Mention the skill by name: "Use the Golang service skill..."

3. **Check logs**
   - Command Palette → "Developer: Show Logs" → "GitHub Copilot"

## Additional Resources

- [Official Skills Specification](https://github.com/anthropics/anthropic-cookbook/tree/main/skills)
- [VS Code Copilot Docs](https://code.visualstudio.com/docs/copilot)
- [Awesome Copilot Skills](https://github.com/terracoda/awesome-copilot)

## Contributing Skills

Have a useful skill pattern? Add it to this directory:

1. Create new folder: `.github/skills/skill-name/`
2. Add `skill.md` with front matter
3. Test with Copilot
4. Submit PR

---

**Ready to build CreatorHub with AI-powered development! 🚀**
