# yt-api Setup & Testing Guide

## Quick Start

Your compiled binary is ready: `build/yt-api`

```bash
# Move to system path (optional)
sudo cp build/yt-api /usr/local/bin/

# Or use directly
./build/yt-api version
```

---

## Setting Up YouTube API Credentials

### Step 1: Create Google Cloud Project

1. Go to [Google Cloud Console](https://console.cloud.google.com/)
2. Click "Select a project" → "New Project"
3. Name it (e.g., "yt-api-testing")
4. Click "Create"

### Step 2: Enable YouTube Data API v3

1. In your project, go to "APIs & Services" → "Library"
2. Search for "YouTube Data API v3"
3. Click on it and click "Enable"

### Step 3: Create OAuth 2.0 Credentials

1. Go to "APIs & Services" → "Credentials"
2. Click "Create Credentials" → "OAuth client ID"
3. If prompted, configure OAuth consent screen:
   - User Type: "External" (for testing)
   - App name: "yt-api"
   - User support email: your email
   - Developer contact: your email
   - Click "Save and Continue"
   - Scopes: Skip (click "Save and Continue")
   - Test users: Add your email
   - Click "Save and Continue" → "Back to Dashboard"
4. Back to "Credentials" → "Create Credentials" → "OAuth client ID"
5. Application type: "Desktop app"
6. Name: "yt-api-cli"
7. Click "Create"
8. **IMPORTANT**: Copy the Client ID and Client Secret

### Step 4: Configure yt-api

Create config file:

```bash
mkdir -p ~/.yt-api
cat > ~/.yt-api/config.yaml << EOF
default_auth: oauth
default_output: json
oauth:
  client_id: "YOUR_CLIENT_ID_HERE"
  client_secret: "YOUR_CLIENT_SECRET_HERE"
EOF
```

Replace `YOUR_CLIENT_ID_HERE` and `YOUR_CLIENT_SECRET_HERE` with values from Step 3.

---

## Testing with Real Credentials

### 1. Authentication

```bash
# Login (will open browser)
./build/yt-api auth login

# Check status
./build/yt-api auth status

# Expected output:
# {
#   "authenticated": true,
#   "auth_type": "oauth",
#   "scopes": ["https://www.googleapis.com/auth/youtube"]
# }
```

### 2. Test Read Operations

```bash
# List your videos
./build/yt-api list videos --mine --part snippet,statistics

# Search for videos
./build/yt-api search --query "golang tutorial" --max-results 5

# List your playlists
./build/yt-api list playlists --mine

# List your subscriptions
./build/yt-api list subscriptions --mine --max-results 10
```

### 3. Test Write Operations (SAFE - Use --dry-run first!)

```bash
# DRY RUN: Preview creating a playlist
./build/yt-api insert playlists \
  --title "Test Playlist" \
  --description "Created by yt-api CLI" \
  --privacy private \
  --dry-run

# If satisfied, create it for real (remove --dry-run)
./build/yt-api insert playlists \
  --title "Test Playlist" \
  --description "Created by yt-api CLI" \
  --privacy private

# You'll get back a JSON response with the playlist ID
# Save the ID for testing other commands
```

### 4. Test with JSON input

```bash
# Create a playlist from JSON
cat > /tmp/playlist.json << EOF
{
  "snippet": {
    "title": "My JSON Playlist",
    "description": "Created from JSON input"
  },
  "status": {
    "privacyStatus": "private"
  }
}
EOF

./build/yt-api insert playlists --input /tmp/playlist.json
```

### 5. Test File Upload (if you have a video file)

```bash
# DRY RUN first
./build/yt-api upload video /path/to/video.mp4 \
  --title "Test Upload" \
  --description "Testing yt-api" \
  --privacy unlisted \
  --dry-run

# Real upload (WARNING: Uses quota!)
# Video uploads cost 1600 quota units
./build/yt-api upload video /path/to/video.mp4 \
  --title "Test Upload" \
  --description "Testing yt-api" \
  --privacy unlisted
```

### 6. Test Specialized Commands

```bash
# Rate a video (replace with real video ID)
./build/yt-api rate dQw4w9WgXcQ like

# Remove rating
./build/yt-api rate dQw4w9WgXcQ none
```

---

## Output Formats

```bash
# JSON (default)
./build/yt-api list videos --mine

# YAML
./build/yt-api list videos --mine -o yaml

# Table (human-readable)
./build/yt-api list videos --mine -o table

# CSV (for spreadsheets)
./build/yt-api list videos --mine -o csv > videos.csv
```

---

## Quota Information

YouTube API has daily quota limits (default: 10,000 units/day):

| Operation | Quota Cost |
|-----------|------------|
| list (read) | 1 unit |
| search | 100 units |
| insert | 50 units |
| update | 50 units |
| delete | 50 units |
| video upload | 1600 units |

Check your quota: [Google Cloud Console Quotas](https://console.cloud.google.com/apis/api/youtube.googleapis.com/quotas)

---

## Troubleshooting

### "quotaExceeded" Error

```
Error: YouTube API quota exceeded.
  Resets: 2026-01-24 00:00:00 PST
  Increase quota: https://console.cloud.google.com/apis/api/youtube.googleapis.com/quotas
```

**Solution**: Wait until midnight Pacific time, or request quota increase in Google Cloud Console.

### "invalid_grant" or "Token has been expired or revoked"

**Solution**:
```bash
./build/yt-api auth logout
./build/yt-api auth login
```

### "Access Not Configured"

**Solution**: Make sure you enabled YouTube Data API v3 in Google Cloud Console.

---

## Cleanup Test Resources

```bash
# List your playlists to get IDs
./build/yt-api list playlists --mine -o table

# Delete test playlist (replace PLxxx with actual ID)
./build/yt-api delete playlists --id PLxxx

# Logout when done testing
./build/yt-api auth logout
```

---

## Shell Completion (Optional)

```bash
# Bash
echo 'eval "$(yt-api completion bash)"' >> ~/.bashrc
source ~/.bashrc

# Zsh
echo 'eval "$(yt-api completion zsh)"' >> ~/.zshrc
source ~/.zshrc

# Fish
yt-api completion fish > ~/.config/fish/completions/yt-api.fish
```

---

## Next Steps

- Read the [README.md](README.md) for complete documentation
- Check [Design Document](docs/plans/2026-01-23-yt-api-cli-design.md) for architecture details
- Review the [YouTube Data API documentation](https://developers.google.com/youtube/v3/docs)

Happy testing! 🚀
