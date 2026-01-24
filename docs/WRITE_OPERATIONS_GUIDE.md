# Write Operations Guide

This guide covers the insert, update, and delete commands for managing YouTube resources.

## Table of Contents

- [Overview](#overview)
- [Insert Operations](#insert-operations)
- [Update Operations](#update-operations)
- [Delete Operations](#delete-operations)
- [Input Methods](#input-methods)
- [Error Handling](#error-handling)
- [Best Practices](#best-practices)

## Overview

The yt-api CLI provides three commands for modifying YouTube resources:

- `insert` - Create new resources
- `update` - Modify existing resources
- `delete` - Remove resources permanently

All commands support multiple input methods and include comprehensive validation.

## Insert Operations

### Create a Playlist

#### Using Flags (Simple)
```bash
# Create a private playlist (default)
yt-api insert playlists \
  --title "My New Playlist" \
  --description "A collection of my favorite videos"

# Create a public playlist
yt-api insert playlists \
  --title "Public Playlist" \
  --description "Public collection" \
  --privacy public

# Create an unlisted playlist
yt-api insert playlists \
  --title "Unlisted Playlist" \
  --privacy unlisted
```

#### Using JSON (Advanced)
```bash
# Create playlist.json
cat > playlist.json << 'EOF'
{
  "snippet": {
    "title": "JSON Playlist",
    "description": "Created from JSON file",
    "tags": ["music", "favorites"],
    "defaultLanguage": "en"
  },
  "status": {
    "privacyStatus": "private"
  }
}
EOF

# Insert from JSON
yt-api insert playlists --input playlist.json
```

#### Mixed Mode (Flags Override JSON)
```bash
# Use JSON as base, override title with flag
yt-api insert playlists \
  --input playlist.json \
  --title "Overridden Title" \
  --privacy public
```

### Add Video to Playlist

```bash
# Add a video to a playlist
yt-api insert playlist-items \
  --playlist-id PLxxxxxxxxxxxxxxxxxxx \
  --video-id dQw4w9WgXcQ

# Using JSON
cat > playlist-item.json << 'EOF'
{
  "snippet": {
    "playlistId": "PLxxxxxxxxxxxxxxxxxxx",
    "resourceId": {
      "kind": "youtube#video",
      "videoId": "dQw4w9WgXcQ"
    },
    "position": 0
  }
}
EOF

yt-api insert playlist-items --input playlist-item.json
```

### Update Video Metadata

Note: Videos.Insert is used for metadata updates when the video already exists.

```bash
# Update video title and description
yt-api insert videos \
  --video-id dQw4w9WgXcQ \
  --title "Updated Video Title" \
  --description "Updated description"

# Update with tags and category
yt-api insert videos \
  --video-id dQw4w9WgXcQ \
  --title "My Video" \
  --tags "tag1,tag2,tag3" \
  --category-id 22 \
  --privacy unlisted
```

## Update Operations

### Update Playlist

```bash
# Update playlist title
yt-api update playlists \
  --id PLxxxxxxxxxxxxxxxxxxx \
  --title "New Playlist Title"

# Update title and description
yt-api update playlists \
  --id PLxxxxxxxxxxxxxxxxxxx \
  --title "Updated Title" \
  --description "Updated description"

# Update privacy status
yt-api update playlists \
  --id PLxxxxxxxxxxxxxxxxxxx \
  --privacy public

# Using JSON
cat > update-playlist.json << 'EOF'
{
  "id": "PLxxxxxxxxxxxxxxxxxxx",
  "snippet": {
    "title": "Completely Updated Playlist",
    "description": "New description"
  },
  "status": {
    "privacyStatus": "unlisted"
  }
}
EOF

yt-api update playlists --input update-playlist.json
```

### Update Video

```bash
# Update video metadata
yt-api update videos \
  --id dQw4w9WgXcQ \
  --title "New Title" \
  --description "New description"

# Update category and tags
yt-api update videos \
  --id dQw4w9WgXcQ \
  --category-id 20 \
  --tags "music,rock,80s"

# Update only specific parts to save quota
yt-api update videos \
  --id dQw4w9WgXcQ \
  --part snippet \
  --title "Title Only Update"
```

### Update Playlist Item

```bash
# Update playlist item position
cat > update-item.json << 'EOF'
{
  "id": "PLIxxxxxxxxxxxxxxxxxxx",
  "snippet": {
    "playlistId": "PLxxxxxxxxxxxxxxxxxxx",
    "resourceId": {
      "kind": "youtube#video",
      "videoId": "dQw4w9WgXcQ"
    },
    "position": 5
  }
}
EOF

yt-api update playlist-items --input update-item.json
```

## Delete Operations

**WARNING**: Delete operations are permanent and cannot be undone. This command is designed for automation and does not prompt for confirmation.

### Delete Playlist

```bash
# Delete a playlist
yt-api delete playlists --id PLxxxxxxxxxxxxxxxxxxx

# Delete with quiet mode (JSON only)
yt-api delete playlists --id PLxxxxxxxxxxxxxxxxxxx --quiet
```

### Delete Video

```bash
# Delete a video permanently
yt-api delete videos --id dQw4w9WgXcQ
```

### Remove Video from Playlist

```bash
# Get playlist item ID first
yt-api list playlist-items --playlist-id PLxxx | jq '.items[0].id'

# Delete the playlist item
yt-api delete playlist-items --id PLIxxxxxxxxxxxxxxxxxxx
```

### Delete Comment

```bash
# Delete a comment you posted
yt-api delete comments --id UgxXXXXXXXXXXXXXXXXX
```

### Unsubscribe from Channel

```bash
# Get subscription ID first
yt-api list subscriptions --mine | jq '.items[] | {id, title: .snippet.title}'

# Delete subscription
yt-api delete subscriptions --id SUBxxxxxxxxxxxxxxxxxxx
```

## Input Methods

### 1. Flag-Based Input

Best for simple operations and common use cases.

**Advantages:**
- Quick and easy
- Self-documenting
- Good for one-off commands

**Example:**
```bash
yt-api insert playlists --title "My Playlist" --privacy private
```

### 2. JSON Input

Best for complex operations and automation.

**Advantages:**
- Full API control
- Reusable configurations
- Better for scripting

**Example:**
```bash
yt-api insert playlists --input playlist-config.json
```

### 3. Mixed Input

Best when you need JSON as a template but want to override specific values.

**Behavior:**
- Flags override JSON fields
- Shallow merge at top-level fields

**Example:**
```bash
# base-config.json has default settings
# Override title for this specific use
yt-api insert playlists \
  --input base-config.json \
  --title "Custom Title" \
  --privacy public
```

## Error Handling

### Common Errors

#### Missing Required Fields

```bash
# Error: Missing title
$ yt-api insert playlists --description "Test"
{"error":{"code":"input_error","message":"Title is required for playlist insert"}}
Error: Title is required for playlist insert
```

#### Missing ID for Update

```bash
# Error: Missing ID
$ yt-api update playlists --title "New Title"
{"error":{"code":"input_error","message":"ID is required for playlist update"}}
Error: ID is required for playlist update
```

#### Invalid Resource

```bash
# Error: Invalid resource type
$ yt-api insert invalid-resource
{"error":{"code":"input_error","message":"Invalid resource: invalid-resource"}}
Error: Invalid resource: invalid-resource
```

#### Authentication Error

```bash
# Error: Not authenticated
$ yt-api insert playlists --title "Test"
{"error":{"code":"auth_error","message":"OAuth credentials not configured..."}}
Error: Authentication failed
```

### Error Exit Codes

- `2` - Authentication error
- `3` - API error
- `4` - Input validation error

### Quiet Mode

Suppress stderr messages, get JSON-only output:

```bash
yt-api insert playlists --title "Test" --quiet > result.json
```

## Best Practices

### 1. Use Private by Default

When creating playlists, they default to private. Make them public explicitly:

```bash
# Safe: Creates private playlist
yt-api insert playlists --title "Test Playlist"

# Explicit: Make it public
yt-api insert playlists --title "Public Playlist" --privacy public
```

### 2. Verify Before Delete

Always verify the ID before deleting:

```bash
# 1. List to get ID
yt-api list playlists --mine | jq '.items[] | {id, title: .snippet.title}'

# 2. Double-check the ID
PLAYLIST_ID="PLxxx"
echo "Deleting playlist: $PLAYLIST_ID"

# 3. Delete
yt-api delete playlists --id "$PLAYLIST_ID"
```

### 3. Use JSON for Repeated Operations

Create template files for common operations:

```bash
# templates/new-playlist.json
{
  "snippet": {
    "title": "REPLACE_ME",
    "description": "Standard description"
  },
  "status": {
    "privacyStatus": "private"
  }
}

# Use with sed to replace title
sed 's/REPLACE_ME/My Playlist/' templates/new-playlist.json > /tmp/playlist.json
yt-api insert playlists --input /tmp/playlist.json
```

### 4. Save Quota with Part Parameter

Only request the parts you need:

```bash
# Default: Updates snippet and status (costs more quota)
yt-api update videos --id xxx --title "New Title"

# Optimized: Only update snippet
yt-api update videos --id xxx --part snippet --title "New Title"
```

### 5. Pipe List to Update

Combine list and update for batch operations:

```bash
# Get all your playlists and update privacy
yt-api list playlists --mine | \
  jq -r '.items[].id' | \
  while read id; do
    yt-api update playlists --id "$id" --privacy unlisted
  done
```

### 6. Use Quiet Mode in Scripts

For automation, use quiet mode and capture JSON:

```bash
#!/bin/bash
RESULT=$(yt-api insert playlists \
  --title "Automated Playlist" \
  --quiet)

PLAYLIST_ID=$(echo "$RESULT" | jq -r '.id')
echo "Created playlist: $PLAYLIST_ID"

# Add videos to new playlist
for video in vid1 vid2 vid3; do
  yt-api insert playlist-items \
    --playlist-id "$PLAYLIST_ID" \
    --video-id "$video" \
    --quiet
done
```

### 7. Validate JSON Before Sending

Use jq to validate JSON files:

```bash
# Validate JSON syntax
jq empty playlist.json && echo "Valid JSON" || echo "Invalid JSON"

# Preview what will be sent
jq '.' playlist.json

# Insert after validation
yt-api insert playlists --input playlist.json
```

## Quota Considerations

Each operation consumes YouTube API quota:

- Insert: 50-1600 units (depends on parts)
- Update: 50-1600 units (depends on parts)
- Delete: 50 units

### Minimize Quota Usage

1. **Use specific parts**: Only include parts you need
2. **Batch operations**: Group related changes
3. **Cache results**: Don't list repeatedly

Example:
```bash
# Inefficient: Uses default parts (snippet,status)
yt-api update videos --id xxx --title "New"

# Efficient: Only uses snippet part
yt-api update videos --id xxx --part snippet --title "New"
```

## Troubleshooting

### Problem: Update Not Working

Check if you're providing the ID:

```bash
# Wrong: Missing ID
yt-api update playlists --title "New Title"

# Correct: Include ID
yt-api update playlists --id PLxxx --title "New Title"
```

### Problem: JSON Not Being Read

Verify file path is absolute or relative from current directory:

```bash
# If file is in current directory
yt-api insert playlists --input ./playlist.json

# Or use absolute path
yt-api insert playlists --input /full/path/to/playlist.json
```

### Problem: Flags Not Overriding JSON

Ensure you're using the correct flag names:

```bash
# Wrong: 'name' doesn't exist
yt-api insert playlists --input base.json --name "Title"

# Correct: Use 'title'
yt-api insert playlists --input base.json --title "Title"
```

## Advanced Examples

### Bulk Playlist Creation

```bash
#!/bin/bash
# Create multiple playlists from a list

TITLES=(
  "Music - Rock"
  "Music - Jazz"
  "Music - Classical"
)

for title in "${TITLES[@]}"; do
  echo "Creating: $title"
  yt-api insert playlists \
    --title "$title" \
    --privacy private \
    --quiet
done
```

### Update All Videos in Playlist

```bash
#!/bin/bash
# Add tag to all videos in a playlist

PLAYLIST_ID="PLxxx"
TAG="from-playlist"

# Get all video IDs
yt-api list playlist-items --playlist-id "$PLAYLIST_ID" --all-pages | \
  jq -r '.items[].snippet.resourceId.videoId' | \
  while read video_id; do
    echo "Updating video: $video_id"
    # Note: This is simplified - real implementation needs to get current tags first
    yt-api update videos --id "$video_id" --tags "$TAG" --quiet
  done
```

### Cleanup Empty Playlists

```bash
#!/bin/bash
# Delete playlists with no items

yt-api list playlists --mine --all-pages | \
  jq -r '.items[] | select(.contentDetails.itemCount == 0) | .id' | \
  while read playlist_id; do
    echo "Deleting empty playlist: $playlist_id"
    yt-api delete playlists --id "$playlist_id"
  done
```

## See Also

- [List Operations Guide](./LIST_OPERATIONS_GUIDE.md)
- [Search Guide](./SEARCH_GUIDE.md)
- [Authentication Guide](./AUTHENTICATION.md)
- [YouTube Data API Documentation](https://developers.google.com/youtube/v3)
