# yt-api CLI Animation Specification

## Overview
A polished 4:5 social media video showcasing yt-api CLI commands in a realistic macOS terminal window.

## Technical Specs
- **Resolution**: 1080 x 1350 (4:5 aspect ratio)
- **Duration**: 15 seconds (450 frames @ 30fps)
- **Format**: MP4
- **Platform**: Optimized for Instagram, TikTok, YouTube Shorts

## Visual Design

### macOS Window
- **Style**: macOS Big Sur terminal
- **Window Color**: Dark theme (#1e1e1e background, #2d2d2d title bar)
- **Traffic Lights**: Standard macOS (red, yellow, green)
- **Shadow**: Subtle drop shadow for depth
- **Animation**: Scales in from 90% to 100% with fade (0-20 frames)

### Terminal Styling
- **Font**: SF Mono / Monaco (system monospace)
- **Font Size**: 18px
- **Line Height**: 1.6
- **Text Color**: #e0e0e0 (light gray)
- **Prompt**: Red ($) symbol
- **Padding**: 24px around content

### YouTube Brand Colors
Commands are color-coded with YouTube-inspired colors:
- **Red (#FF0000)**: Title and prompt
- **Yellow (#FFD600)**: List command
- **Green (#00E676)**: Upload command
- **Orange (#FF6E40)**: Search command
- **Purple (#E040FB)**: Playlist command
- **Cyan (#4FC3F7)**: JSON output

## Animation Sequence

### Frame 0-20: Introduction
- Window scales in (90% → 100%)
- Fade in (opacity 0 → 1)
- Background: Light gray (#f5f5f5)

### Frame 20-40: Title
- "yt-api CLI" appears
- Font: 28px, bold, red (#FF0000)
- Position: Top of terminal

### Frame 40-130: Command 1 - List Videos
**Command**: `yt-api list videos --mine`
- Typewriter effect (40 frames)
- Blinking cursor during typing
- JSON output appears after command completes
- Color: Yellow (#FFD600)

**Output**:
```json
{
  "items": [
    {
      "id": "dQw4w9WgXcQ",
      "title": "My Latest Video",
      "views": "1,234,567"
    }
  ]
}
```

### Frame 130-230: Command 2 - Upload Video
**Command**: `yt-api upload video my-video.mp4 --title 'New Upload'`
- Typewriter effect (45 frames)
- Progress bar animation
- Success JSON response
- Color: Green (#00E676)

**Output**:
```
Uploading... ████████████████ 100%
{
  "id": "abc123xyz",
  "status": "uploaded",
  "url": "youtube.com/watch?v=abc123xyz"
}
```

### Frame 230-330: Command 3 - Search
**Command**: `yt-api search --query "remotion tutorial"`
- Typewriter effect (40 frames)
- Search results in JSON
- Color: Orange (#FF6E40)

**Output**:
```json
{
  "items": [
    {
      "videoId": "xyz789",
      "title": "Learn Remotion in 10 Minutes",
      "channelTitle": "Code Academy"
    }
  ]
}
```

### Frame 330-430: Command 4 - Create Playlist
**Command**: `yt-api insert playlist --title "My Favorites"`
- Typewriter effect (40 frames)
- Playlist creation confirmation
- Color: Purple (#E040FB)

**Output**:
```json
{
  "id": "PLxxxxxxxxxxx",
  "title": "My Favorites",
  "privacy": "private"
}
```

### Frame 400-450: Footer
- GitHub URL appears: `github.com/nerveband/youtube-api-cli`
- Color: Gray (#888)
- Position: Bottom center
- Font: 16px, system-ui

## Interactive Elements

### Typewriter Effect
- Characters appear one by one
- Speed: ~1.3 chars per frame
- Smooth and realistic

### Cursor Blink
- Blinks every 15 frames (0.5 seconds)
- Only shows while typing
- Character: ▊ (vertical bar)
- Opacity: 0.8

### Output Fade
- Appears 10 frames after command completes
- Fade duration: 10 frames
- Smooth opacity transition

## File Structure
```
demo-animation/
├── src/
│   ├── Root.tsx           # Composition registration
│   ├── YtCliDemo.tsx      # Main animation component
│   ├── MacWindow.tsx      # macOS window wrapper
│   ├── TerminalLine.tsx   # Individual command line
│   └── index.ts           # Entry point
├── package.json
├── tsconfig.json
├── remotion.config.ts
└── README.md
```

## Usage

### Preview
```bash
npm start
# Opens http://localhost:3000
```

### Render
```bash
npm run build
# Creates out/video.mp4
```

### Customize
Edit `src/YtCliDemo.tsx` to:
- Change commands
- Adjust colors
- Modify timing
- Update output

## Export Settings
- **Codec**: H.264
- **Quality**: High
- **Format**: JPEG frames
- **Audio**: None (visual only)

## Social Media Optimization
- **Instagram Reels**: ✓ (4:5 format)
- **TikTok**: ✓ (optimized vertical)
- **YouTube Shorts**: ✓ (supports 4:5)
- **Twitter**: ✓ (native video)

## Accessibility
- High contrast text (#e0e0e0 on #1e1e1e)
- Clear, readable font (SF Mono)
- Sufficient animation duration for reading
- Color-blind friendly (uses distinct colors)
