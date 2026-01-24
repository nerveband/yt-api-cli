# Phase 6: Specialized Commands - Implementation Complete

## Overview

Phase 6 adds five specialized YouTube API commands that don't fit into standard CRUD operations (list, insert, update, delete). These commands provide access to YouTube-specific features like rating videos, managing watermarks, moderating comments, and reporting abuse.

## Implemented Commands

### 1. rate - Rate Videos

Rate YouTube videos with like, dislike, or remove rating.

```bash
# Like a video
yt-api rate dQw4w9WgXcQ like

# Dislike a video
yt-api rate dQw4w9WgXcQ dislike

# Remove rating
yt-api rate dQw4w9WgXcQ none
```

**Features:**
- Validates rating values (like, dislike, none)
- Returns structured JSON response with status
- Maps to YouTube API: `videos.rate()`

**Output:**
```json
{
  "status": "rated",
  "video_id": "dQw4w9WgXcQ",
  "rating": "like"
}
```

### 2. set watermark - Set Channel Watermark

Upload and configure a watermark image for your channel.

```bash
# Set basic watermark
yt-api set watermark logo.png

# Set watermark with timing
yt-api set watermark logo.png --timing-type offsetFromStart --offset-ms 15000

# Set watermark with duration
yt-api set watermark logo.png --timing-type offsetFromStart --offset-ms 15000 --duration-ms 5000
```

**Features:**
- Supports file paths, stdin, and URLs (via upload handler)
- Optional timing configuration (offsetFromStart, offsetFromEnd)
- Optional offset and duration in milliseconds
- Maps to YouTube API: `watermarks.set()`

**Flags:**
- `--timing-type` - Timing type: offsetFromStart, offsetFromEnd
- `--offset-ms` - Offset in milliseconds
- `--duration-ms` - Duration in milliseconds

**Output:**
```json
{
  "status": "watermark_set",
  "image_file": "logo.png",
  "timing_type": "offsetFromStart",
  "offset_ms": 15000,
  "duration_ms": 5000
}
```

### 3. unset watermark - Remove Channel Watermark

Remove the watermark image from your channel.

```bash
yt-api unset watermark
```

**Features:**
- Simple command with no arguments
- Maps to YouTube API: `watermarks.unset()`

**Output:**
```json
{
  "status": "watermark_unset"
}
```

### 4. moderate comment - Set Comment Moderation Status

Moderate comments by setting their status or banning authors.

```bash
# Publish a comment
yt-api moderate comment UgxKREWcD published

# Reject a comment
yt-api moderate comment UgxKREWcD rejected

# Ban comment author
yt-api moderate comment UgxKREWcD --ban-author

# Reject and ban author
yt-api moderate comment UgxKREWcD rejected --ban-author
```

**Features:**
- Set moderation status: heldForReview, published, rejected
- Optional --ban-author flag (can be used alone or with status)
- Validates status values
- Maps to YouTube API: `comments.setModerationStatus()`

**Flags:**
- `--ban-author` - Ban the comment author

**Output:**
```json
{
  "status": "moderated",
  "comment_id": "UgxKREWcD",
  "moderation_status": "published",
  "ban_author": true
}
```

### 5. report video - Report Abuse

Report a video for abuse or policy violations.

```bash
# Report as spam
yt-api report video dQw4w9WgXcQ spam

# Report with additional details
yt-api report video dQw4w9WgXcQ violence --comments "Description of violation"

# Report with secondary reason
yt-api report video dQw4w9WgXcQ violence --secondary-reason-id graphic --comments "Details"
```

**Features:**
- Primary reason ID (spam, violence, hateful, etc.)
- Optional secondary reason ID
- Optional additional comments
- Maps to YouTube API: `videos.reportAbuse()`

**Flags:**
- `--secondary-reason-id` - Secondary reason ID
- `--comments` - Additional comments about the report

**Common Reason IDs:**
- spam - Spam or misleading
- violence - Violent or repulsive content
- hateful - Hateful or abusive content
- harmful - Harmful dangerous acts
- childAbuse - Child abuse
- infringesRights - Infringes my rights

**Output:**
```json
{
  "status": "reported",
  "video_id": "dQw4w9WgXcQ",
  "reason_id": "violence",
  "secondary_reason_id": "graphic",
  "comments": "Details"
}
```

## Implementation Details

### File Structure

```
internal/commands/
├── specialized.go       # All 5 specialized commands
├── specialized_test.go  # Comprehensive test coverage
└── root.go             # Updated with new commands
```

### Design Patterns

1. **Consistent Command Structure**
   - All commands follow existing patterns
   - Use cobra for CLI framework
   - Proper argument validation
   - Structured error handling

2. **Authentication**
   - Uses existing auth manager
   - Supports OAuth and service accounts
   - Consistent error messages

3. **Error Handling**
   - Input validation before API calls
   - Proper exit codes (ExitInputError, ExitAuthError, ExitAPIError)
   - Uses apierror.HandleGoogleAPIError for API errors

4. **Output Format**
   - All commands return JSON by default
   - Supports yaml, csv, table via global flags
   - Consistent status messages

5. **Testing**
   - TDD approach (tests written first)
   - Uses exitFunc for testability
   - Comprehensive test coverage for all commands
   - Tests validation, error handling, and success cases

### YouTube API Mapping

| Command | YouTube API Method | Notes |
|---------|-------------------|-------|
| rate | videos.rate() | Requires video ID and rating |
| set watermark | watermarks.set() | Uses Media() for upload |
| unset watermark | watermarks.unset() | Simple call, no body |
| moderate comment | comments.setModerationStatus() | Accepts array of IDs |
| report video | videos.reportAbuse() | Requires VideoAbuseReport |

### Key Features

1. **Watermark Upload Handler**
   - Reuses existing upload handler infrastructure
   - Supports files, stdin, and URLs
   - Proper content type detection
   - Resource cleanup with defer

2. **Validation**
   - Rating values (like, dislike, none)
   - Moderation status (heldForReview, published, rejected)
   - Required parameters checked before API calls
   - Clear error messages

3. **Flexible Moderation**
   - Status can be set alone
   - --ban-author can be used alone
   - Both can be combined
   - Validates at least one is provided

## Test Coverage

All specialized commands have comprehensive test coverage:

```
TestRateVideoLike                  - Test liking a video
TestRateVideoDislike               - Test disliking a video
TestRateVideoNone                  - Test removing rating
TestRateVideoInvalidRating         - Test validation
TestRateMissingArgs                - Test argument validation

TestSetWatermark                   - Test basic watermark upload
TestSetWatermarkWithTiming         - Test with timing options

TestUnsetWatermark                 - Test watermark removal

TestModerateCommentPublished       - Test publishing comment
TestModerateCommentRejected        - Test rejecting comment
TestModerateCommentBanAuthor       - Test banning author
TestModerateCommentInvalidStatus   - Test validation

TestReportVideoSpam                - Test basic report
TestReportVideoViolence            - Test with additional options
TestReportMissingArgs              - Test argument validation
```

## Usage Examples

### Rate Videos
```bash
# Like
yt-api rate dQw4w9WgXcQ like

# Unlike (remove rating)
yt-api rate dQw4w9WgXcQ none
```

### Manage Watermarks
```bash
# Set from file
yt-api set watermark logo.png

# Set from URL
yt-api set watermark https://example.com/logo.png

# Set with timing (show after 15 seconds)
yt-api set watermark logo.png --timing-type offsetFromStart --offset-ms 15000

# Remove
yt-api unset watermark
```

### Moderate Comments
```bash
# Publish
yt-api moderate comment UgxKREWcD published

# Hold for review
yt-api moderate comment UgxKREWcD heldForReview

# Reject and ban
yt-api moderate comment UgxKREWcD rejected --ban-author
```

### Report Videos
```bash
# Simple report
yt-api report video VIDEO_ID spam

# Detailed report
yt-api report video VIDEO_ID violence \
  --secondary-reason-id graphic \
  --comments "Contains graphic violence"
```

## Command Line Help

All commands include comprehensive help:

```bash
yt-api rate --help
yt-api set --help
yt-api set watermark --help
yt-api unset --help
yt-api unset watermark --help
yt-api moderate --help
yt-api moderate comment --help
yt-api report --help
yt-api report video --help
```

## Integration with Existing Features

1. **Global Flags**
   - All commands support --output, --quiet, --config, etc.
   - Consistent with other commands

2. **Authentication**
   - Uses same auth infrastructure as other commands
   - Supports OAuth and service accounts

3. **Error Handling**
   - Uses output.HandleError for consistency
   - Proper exit codes for automation

4. **Upload Handler**
   - Watermark upload reuses upload handler
   - Supports same sources as video/thumbnail/caption upload

## Future Enhancements

Possible additions for Phase 7 or future versions:

1. **Batch Operations**
   - Rate multiple videos at once
   - Moderate multiple comments

2. **Interactive Mode**
   - Prompt for confirmation on sensitive operations
   - Preview before executing

3. **Additional Resources**
   - Channel banners
   - Broadcast controls
   - Live stream management

## Conclusion

Phase 6 successfully implements all specialized YouTube API commands. The implementation:

- Follows established patterns from previous phases
- Provides comprehensive error handling and validation
- Includes full test coverage
- Maintains consistency with existing commands
- Adds powerful YouTube-specific functionality

All commands are production-ready and fully documented.
