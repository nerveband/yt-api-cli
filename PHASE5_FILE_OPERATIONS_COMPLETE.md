# Phase 5: File Operations - Implementation Complete

## Overview
Phase 5 adds comprehensive file upload and download capabilities to the yt-api CLI, enabling users to upload videos, thumbnails, captions, and download caption files.

## Implementation Summary

### 1. Upload Handler (`internal/upload/handler.go`)
**Purpose**: Manages file input from various sources for uploads.

**Features**:
- **Multiple input sources**:
  - File paths (e.g., `./video.mp4`)
  - Stdin (using `-` as the file path)
  - URL support (placeholder for future implementation)
- **Content type detection**: Automatically detects MIME types for:
  - Videos: mp4, mov, avi, mkv, webm, flv, wmv, m4v
  - Images: jpg, jpeg, png, gif
  - Captions: srt, vtt, sbv, sub
- **Resource cleanup**: Proper file handle management
- **Error handling**: Validates file existence and accessibility

**Test Coverage**: 5 tests covering file handling, stdin, content type detection, and cleanup

### 2. Progress Reporter (`internal/upload/progress.go`)
**Purpose**: Tracks and displays upload progress to stderr.

**Features**:
- **Progress display**: Shows percentage, bytes transferred, total size, and ETA
- **Intelligent throttling**: Updates only when:
  - At least 100KB has been transferred, OR
  - At least 1% progress has been made, OR
  - Minimum time interval (500ms) has passed
- **Quiet mode support**: Respects `--quiet` flag to suppress all output
- **Unknown size handling**: Works gracefully when total size is unknown (e.g., stdin)
- **ETA calculation**: Estimates time remaining based on transfer rate
- **Human-readable formatting**:
  - Bytes: B, KB, MB, GB, TB
  - Duration: Xh Ym Zs format
- **Thread-safe**: Uses mutex for concurrent access

**Format Example**: `Uploading... 45% (450MB / 1GB) ETA: 2m 30s`

**Test Coverage**: 8 tests covering progress updates, throttling, ETA, formatting, and quiet mode

### 3. Upload Command (`internal/commands/upload.go`)
**Purpose**: Implements the `upload` command with three subcommands.

#### Subcommands

##### `upload video <file>`
Upload video files with resumable upload support.

**Flags**:
- `--title` (required): Video title
- `--description`: Video description
- `--privacy`: Privacy status (public, private, unlisted) - default: private
- `--category-id`: YouTube category ID - default: 22 (People & Blogs)
- `--tags`: Comma-separated list of tags

**Features**:
- Resumable upload with progress tracking
- Real-time progress display to stderr
- Validates file before authentication (early error detection)

**Examples**:
```bash
# Upload from file
yt-api upload video ./video.mp4 --title "My Video" --privacy unlisted

# Upload from stdin
cat video.mp4 | yt-api upload video - --title "Piped Video"

# Upload with full metadata
yt-api upload video ./video.mp4 \
  --title "Tutorial Video" \
  --description "Learn how to use the API" \
  --tags "tutorial,api,youtube" \
  --category-id 27 \
  --privacy public
```

##### `upload thumbnail <file>`
Upload a thumbnail image for a video.

**Flags**:
- `--video-id` (required): Video ID to set thumbnail for

**Examples**:
```bash
yt-api upload thumbnail ./thumb.jpg --video-id VIDxxx
```

##### `upload caption <file>`
Upload caption/subtitle files.

**Flags**:
- `--video-id` (required): Video ID
- `--language` (required): Caption language code (e.g., en, es, fr)
- `--name`: Caption track name

**Examples**:
```bash
# Upload SRT captions
yt-api upload caption ./en.srt --video-id VIDxxx --language en

# Upload with custom name
yt-api upload caption ./en.srt --video-id VIDxxx --language en --name "English CC"
```

**Test Coverage**: 4 tests covering video, thumbnail, caption uploads and error handling

### 4. Download Command (`internal/commands/download.go`)
**Purpose**: Implements the `download` command for retrieving files from YouTube.

#### Subcommands

##### `download caption`
Download caption/subtitle files.

**Flags**:
- `--caption-id` (required): Caption track ID
- `--output`: Output file path or `-` for stdout - default: stdout
- `--format`: Caption format (srt, sbv, vtt) - default: srt

**Features**:
- Download to file or stdout
- Multiple format support
- JSON success message when downloading to file
- Clean passthrough when outputting to stdout

**Examples**:
```bash
# Download to file
yt-api download caption --caption-id CAPxxx --output captions.srt

# Download to stdout (for piping)
yt-api download caption --caption-id CAPxxx --output -

# Download in VTT format
yt-api download caption --caption-id CAPxxx --output en.vtt --format vtt
```

**Test Coverage**: 3 tests covering file output, stdout output, and validation

## Error Handling

### Exit Codes
- `ExitInputError (4)`: File not found, invalid path, or file access errors
- `ExitAuthError (2)`: Authentication failures
- `ExitAPIError (3)`: YouTube API errors during upload/download

### Error Flow
1. **File validation first**: Check file existence/accessibility before authentication
2. **Clear error messages**: Both JSON (stdout) and human-readable (stderr)
3. **Proper cleanup**: Resources are cleaned up even on errors

## Integration

### Root Command Integration
Added to `internal/commands/root.go`:
```go
rootCmd.AddCommand(newUploadCommand())
rootCmd.AddCommand(newDownloadCommand())
```

### Global Flags Support
All upload/download commands respect:
- `--quiet`: Suppresses progress output to stderr
- `--output`: Controls JSON output format
- `--auth-type`: Authentication method selection
- `--config`: Custom config file path

## Testing

### Test Statistics
- **Total test files**: 4 (handler_test.go, progress_test.go, upload_test.go, download_test.go)
- **Total tests**: 20 tests
- **Coverage**: All major functionality covered
- **Status**: ✅ All tests passing

### Test Categories
1. **Unit tests**: Handler, progress reporter
2. **Integration tests**: Command execution with mocked auth
3. **Error handling**: Invalid inputs, missing files, missing flags
4. **Edge cases**: Stdin input, unknown file sizes, content type detection

## File Structure
```
internal/
├── commands/
│   ├── upload.go          (358 lines) - Upload command implementation
│   ├── upload_test.go     (178 lines) - Upload tests
│   ├── download.go        (170 lines) - Download command implementation
│   ├── download_test.go   (119 lines) - Download tests
│   └── root.go            (modified)  - Added upload/download commands
└── upload/
    ├── handler.go         (123 lines) - File input handler
    ├── handler_test.go    (156 lines) - Handler tests
    ├── progress.go        (211 lines) - Progress reporter
    └── progress_test.go   (162 lines) - Progress tests
```

**Total lines added**: 1,479 lines
**Total lines removed**: 7 lines (placeholder file)

## Future Enhancements (Not in Phase 5)

### URL Download Support
The handler has a placeholder for URL downloads:
```go
// Handle URL (not implemented yet)
return nil, fmt.Errorf("URL downloads not yet implemented")
```

To implement:
1. Add HTTP client with progress tracking
2. Download to temporary file
3. Show download progress to stderr
4. Clean up temp file after upload

### Additional Features
- Resume interrupted uploads (YouTube API supports this)
- Batch uploads from directory
- Video download (requires different API permissions)
- Playlist thumbnail upload
- Channel banner upload

## Verification

### Build Status
✅ Clean build with no errors
```bash
$ go build ./cmd/yt-api
```

### Test Status
✅ All tests passing
```bash
$ go test ./...
ok      github.com/nerveband/yt-api/internal/upload     0.555s
ok      github.com/nerveband/yt-api/internal/commands   0.415s
```

### Command Help
All commands have comprehensive help text:
```bash
$ yt-api upload --help
$ yt-api upload video --help
$ yt-api upload thumbnail --help
$ yt-api upload caption --help
$ yt-api download --help
$ yt-api download caption --help
```

## Key Design Decisions

### 1. Progress to stderr, JSON to stdout
- Keeps stdout clean for JSON output
- Allows progress monitoring while preserving structured data
- Enables easy piping: `yt-api upload video test.mp4 --title "Test" | jq .id`

### 2. Validate files before authentication
- Faster feedback for file errors
- Avoids unnecessary auth overhead
- Proper exit code (4) for input errors

### 3. Intelligent progress throttling
- Prevents excessive updates that slow down transfers
- Balances user feedback with performance
- Configurable thresholds (100KB or 1% change)

### 4. Support for stdin
- Enables piping from other commands
- Useful for automation and scripts
- Example: `cat video.mp4 | yt-api upload video - --title "Test"`

### 5. Thread-safe progress reporter
- Safe for concurrent uploads (future feature)
- Prevents garbled output
- Uses mutex for state management

## Compliance with Requirements

### ✅ Required Features
- [x] Video upload with resumable upload support
- [x] Thumbnail upload
- [x] Caption upload
- [x] Caption download
- [x] Progress reporting (percentage, bytes, ETA)
- [x] File path input support
- [x] Stdin input support
- [x] URL input placeholder (ready for future implementation)
- [x] Content type detection
- [x] Proper error handling with correct exit codes
- [x] Respect --quiet flag
- [x] Clean stdout for JSON output

### ✅ Code Quality
- [x] TDD approach (tests written first)
- [x] Comprehensive test coverage
- [x] Follows existing patterns
- [x] Proper documentation
- [x] Clean code structure
- [x] Go best practices

### ✅ Integration
- [x] Reuses config infrastructure
- [x] Reuses auth infrastructure
- [x] Reuses output formatting
- [x] Reuses error handling
- [x] Consistent with existing commands

## Commit Information

**Commit**: 1fc28dc
**Message**: "Implement Phase 5: File upload and download operations"
**Files changed**: 10 files
**Lines changed**: +1479, -7
**Status**: ✅ Committed

## Conclusion

Phase 5 is complete and fully functional. The implementation provides robust file upload and download capabilities with excellent user experience, comprehensive error handling, and extensive test coverage. The code follows all project patterns and integrates seamlessly with existing infrastructure.

**Next Steps**: Ready for Phase 6 (Specialized commands) or final polish in Phase 7.
