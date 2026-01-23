# yt-api CLI Design Document

**Date:** 2026-01-23
**Status:** Approved
**Goal:** Go binary CLI with 1:1 parity to YouTube Data API v3, optimized for LLM and automation use.

---

## Overview

`yt-api` is a command-line interface for the YouTube Data API v3. It provides complete API coverage in a format optimized for LLMs, scripts, and automation tools. JSON output by default, structured errors, and flexible input methods make it easy to integrate into any workflow.

---

## Design Decisions

| Decision | Choice |
|----------|--------|
| Authentication | OAuth 2.0 (default) + Service account support |
| Output format | JSON default, with YAML, CSV, table via `--output` flag |
| Command structure | Action-based: `yt-api <action> <resource>` |
| Binary name | `yt-api` |
| Error handling | Structured JSON to stdout + human-readable to stderr |
| Config storage | `~/.yt-api/` single directory |
| File uploads | File path, stdin, and URL support |

---

## Project Structure

```
yt-api/
├── cmd/
│   └── yt-api/
│       └── main.go           # Entry point, CLI setup
├── internal/
│   ├── auth/
│   │   ├── oauth.go          # OAuth 2.0 browser flow
│   │   └── service.go        # Service account auth
│   ├── client/
│   │   └── youtube.go        # YouTube API client wrapper
│   ├── commands/
│   │   ├── list.go           # yt-api list <resource>
│   │   ├── insert.go         # yt-api insert <resource>
│   │   ├── update.go         # yt-api update <resource>
│   │   ├── delete.go         # yt-api delete <resource>
│   │   ├── upload.go         # yt-api upload video/caption/thumbnail
│   │   ├── download.go       # yt-api download caption
│   │   ├── search.go         # yt-api search
│   │   └── auth.go           # yt-api auth login/logout/status
│   ├── config/
│   │   └── config.go         # Config loading from ~/.yt-api/
│   ├── output/
│   │   └── formatter.go      # JSON/YAML/CSV/table formatting
│   └── upload/
│       └── handler.go        # File/stdin/URL upload handling
├── go.mod
├── go.sum
└── README.md
```

### Key Dependencies

- `github.com/spf13/cobra` - CLI framework
- `google.golang.org/api/youtube/v3` - Official YouTube API client
- `golang.org/x/oauth2` - OAuth 2.0 handling

---

## Command Structure

### Global Flags

```
--output, -o      Output format: json (default), yaml, csv, table
--quiet, -q       Suppress stderr messages
--config          Path to config file (default: ~/.yt-api/config.yaml)
--auth-type       Auth method: oauth (default), service-account
```

### Command Mapping to YouTube API

| Command | API Methods Covered |
|---------|---------------------|
| `yt-api auth login` | OAuth flow / load service account |
| `yt-api auth logout` | Clear stored tokens |
| `yt-api auth status` | Show current auth state |
| `yt-api list <resource>` | All `.list()` methods |
| `yt-api insert <resource>` | All `.insert()` methods |
| `yt-api update <resource>` | All `.update()` methods |
| `yt-api delete <resource>` | All `.delete()` methods |
| `yt-api upload video` | videos.insert with file upload |
| `yt-api upload thumbnail` | thumbnails.set |
| `yt-api upload caption` | captions.insert |
| `yt-api download caption` | captions.download |
| `yt-api search` | search.list |
| `yt-api rate <video-id>` | videos.rate |
| `yt-api set watermark` | watermarks.set |
| `yt-api unset watermark` | watermarks.unset |
| `yt-api moderate comment` | comments.setModerationStatus |
| `yt-api report video` | videos.reportAbuse |

### Supported Resources

For `list`, `insert`, `update`, `delete` commands:

- `videos`
- `channels`
- `playlists`
- `playlist-items`
- `playlist-images`
- `comments`
- `comment-threads`
- `captions`
- `channel-sections`
- `subscriptions`
- `members`
- `memberships-levels`
- `i18n-languages`
- `i18n-regions`
- `video-categories`
- `abuse-reasons`

---

## Authentication

### OAuth 2.0 Flow (Default)

```bash
# First-time setup - opens browser for Google login
yt-api auth login

# Tokens stored in ~/.yt-api/tokens.json
# Auto-refreshes when expired
```

### Service Account Flow

```bash
# Point to service account JSON
yt-api auth login --auth-type service-account --credentials ./service-account.json

# Or set via environment
export YT_API_CREDENTIALS=/path/to/service-account.json
yt-api --auth-type service-account list videos
```

### Configuration File

Location: `~/.yt-api/config.yaml`

```yaml
default_auth: oauth          # or "service-account"
default_output: json         # json, yaml, csv, table
oauth:
  client_id: "..."           # User provides their own OAuth app
  client_secret: "..."
service_account:
  credentials_file: ""       # Path to JSON key file
```

### Environment Variable Overrides

```
YT_API_AUTH_TYPE       - oauth or service-account
YT_API_OUTPUT          - json, yaml, csv, table
YT_API_CLIENT_ID       - OAuth client ID
YT_API_CLIENT_SECRET   - OAuth client secret
YT_API_CREDENTIALS     - Service account JSON path
```

---

## Input/Output Design

### Output Formats

```bash
# JSON (default) - structured for LLMs
yt-api list videos --channel-id UC123
{"items": [...], "pageInfo": {...}, "nextPageToken": "..."}

# Table - human readable
yt-api list videos --channel-id UC123 -o table
ID           TITLE                    VIEWS     PUBLISHED
abc123       My Video                 1000      2024-01-15

# YAML - config-friendly
yt-api list videos --channel-id UC123 -o yaml

# CSV - spreadsheet/data processing
yt-api list videos --channel-id UC123 -o csv
```

### Error Handling

**stdout (for LLM parsing):**
```json
{"error": {"code": "quotaExceeded", "message": "...", "status": 403}}
```

**stderr (for humans with actionable details):**
```
Error: YouTube API quota exceeded.
  Used: 10,000 / 10,000 units today
  This request costs: 1,600 units (video upload)
  Resets: 2024-01-24 00:00:00 PST
  Increase quota: https://console.cloud.google.com/apis/api/youtube.googleapis.com/quotas
```

**Exit Codes:**
- `0` = success
- `1` = general error
- `2` = auth error
- `3` = API error (quota, permissions, etc.)
- `4` = input error (bad flags, missing required params)

### Upload Input Methods

```bash
# File path
yt-api upload video ./video.mp4 --title "My Video"

# Stdin
cat video.mp4 | yt-api upload video - --title "My Video"

# URL (downloads first, shows progress on stderr)
yt-api upload video https://example.com/video.mp4 --title "My Video"
```

---

## LLM & Automation Features

### Predictable Output

- All successful responses include the raw API response in chosen format
- Pagination via `--max-results` and `--page-token` flags
- `--all-pages` flag fetches everything (with rate limiting)

### Discovery Commands

```bash
# List all available resources
yt-api list --help

# Show required/optional params for any command
yt-api upload video --help

# Validate without executing (dry run)
yt-api upload video ./vid.mp4 --title "Test" --dry-run
```

### Progress Handling

```bash
# Upload progress goes to stderr (keeps stdout clean for parsing)
yt-api upload video large-file.mp4 --title "Big Video"
# stderr: Uploading... 45% (450MB / 1GB) ETA: 2m 30s
# stdout: {"id": "xyz789", "status": "uploaded", ...}

# Quiet mode suppresses all stderr
yt-api upload video large-file.mp4 --title "Big Video" -q
# stdout only: {"id": "xyz789", ...}
```

### Idempotency Helpers

- `--if-not-exists` for inserts (check before creating)
- Operations return existing resource if duplicate detected

---

## Implementation Phases

### Phase 1: Foundation
- Project scaffolding with Cobra CLI
- Config loading from `~/.yt-api/`
- Output formatter (JSON/YAML/CSV/table)
- Error handling structure

### Phase 2: Authentication
- OAuth 2.0 browser flow with token storage
- Service account support
- `auth login`, `auth logout`, `auth status` commands

### Phase 3: Core Read Operations
- `list` command for all resources
- `search` command
- Pagination support (`--max-results`, `--page-token`, `--all-pages`)

### Phase 4: Write Operations
- `insert`, `update`, `delete` commands
- Input from flags or stdin JSON

### Phase 5: File Operations
- `upload video` with resumable uploads
- `upload thumbnail`, `upload caption`
- `download caption`
- File/stdin/URL input handling

### Phase 6: Specialized Commands
- `rate`, `set watermark`, `unset watermark`
- `moderate comment`, `report video`

### Phase 7: Polish
- `--dry-run` support
- `--if-not-exists` idempotency
- Comprehensive `--help` for all commands
- Shell completions (bash, zsh, fish)

---

## Security Considerations

- CLI does not ship with embedded OAuth credentials
- Users must create their own Google Cloud project and OAuth app
- Tokens stored with restrictive file permissions (0600)
- Service account keys never logged or included in error output
