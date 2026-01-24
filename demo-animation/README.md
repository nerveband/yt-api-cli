# yt-api CLI Demo Animation

A 4:5 (1080x1350) Remotion animation showcasing the core commands of yt-api CLI in a macOS terminal window.

## Preview

This animation demonstrates:
- **List videos** - View your YouTube videos
- **Upload** - Upload videos with progress
- **Search** - Search for videos
- **Create playlist** - Manage playlists

## Running

```bash
# Install dependencies
npm install

# Start Remotion Studio
npm start

# Render video
npm run build
```

The video will be rendered to `out/video.mp4`.

## Design

- **Aspect Ratio**: 4:5 (1080x1350) - optimized for social media
- **Style**: macOS Big Sur terminal window with traffic lights
- **Colors**: YouTube brand colors (red, yellow, green, purple, orange)
- **Duration**: 15 seconds (450 frames @ 30fps)
- **Font**: SF Mono (macOS system monospace font)

## Animation Flow

1. Window scales in with fade (frames 0-20)
2. Title appears (frame 20)
3. Command 1: List videos (frames 40-130)
4. Command 2: Upload video (frames 130-230)
5. Command 3: Search (frames 230-330)
6. Command 4: Create playlist (frames 330-430)
7. Footer with GitHub link (frame 400+)

Each command has:
- Typewriter effect for the command
- Blinking cursor while typing
- JSON output appears after command completes
- Color-coded output (YouTube brand colors)
