# Phase 2 Implementation: Authentication System

## Overview
Phase 2 implements complete authentication support for the yt-api CLI, including OAuth 2.0 browser flow and service account authentication.

## Implemented Features

### 1. OAuth 2.0 Browser Flow (`internal/auth/oauth.go`)
- **Browser-based authentication**: Opens browser for Google account login
- **Token storage**: Saves tokens to `~/.yt-api/tokens.json` with 0600 permissions
- **Auto-refresh**: Automatically refreshes expired tokens
- **Configuration**: Reads client ID and secret from config file or environment variables

Key functions:
- `NewOAuthConfig()` - Creates OAuth2 configuration
- `StartOAuthFlow()` - Initiates browser-based OAuth flow
- `GetOAuthClient()` - Returns authenticated HTTP client with auto-refresh
- `SaveToken()` - Saves token with secure permissions (0600)

### 2. Service Account Authentication (`internal/auth/service.go`)
- **JWT-based authentication**: Uses service account JSON key file
- **Security**: Never exposes private keys in error messages
- **Configuration**: Supports config file, --credentials flag, and YT_API_CREDENTIALS env var
- **Validation**: Validates credentials file before attempting authentication

Key functions:
- `GetServiceAccountClient()` - Creates authenticated HTTP client from service account
- `ValidateServiceAccountFile()` - Validates service account file exists and is readable

### 3. Authentication Manager (`internal/auth/manager.go`)
- **Unified interface**: Single entry point for getting authenticated HTTP client
- **Auto-detection**: Automatically uses OAuth or service account based on config
- **Error handling**: Provides helpful error messages with suggestions

Key functions:
- `NewManager()` - Creates authentication manager
- `GetHTTPClient()` - Returns authenticated HTTP client based on config

### 4. Auth Commands (`internal/commands/auth.go`)

#### `yt-api auth login`
- Starts OAuth flow (opens browser) or loads service account credentials
- Saves OAuth tokens to `~/.yt-api/tokens.json`
- Validates service account credentials
- Supports both --auth-type flag and config setting

#### `yt-api auth logout`
- Removes OAuth tokens from `~/.yt-api/tokens.json`
- Does not affect service account authentication
- Shows status even if not logged in

#### `yt-api auth status`
- Shows current authentication state
- Displays auth type (oauth or service-account)
- Shows token expiration for OAuth
- Shows credentials file path for service account
- Validates credentials without making API calls

### 5. YouTube Client Integration (`internal/client/youtube.go`)
- **Updated Client struct**: Now includes YouTube service
- **NewClient()**: Creates YouTube API client with authenticated HTTP client
- **Service access**: Exposes `*youtube.Service` for API operations

## Configuration

### OAuth 2.0
```yaml
# ~/.yt-api/config.yaml
default_auth: oauth
oauth:
  client_id: "YOUR_CLIENT_ID"
  client_secret: "YOUR_CLIENT_SECRET"
```

### Service Account
```yaml
# ~/.yt-api/config.yaml
default_auth: service-account
service_account:
  credentials_file: "/path/to/service-account.json"
```

### Environment Variables
- `YT_API_AUTH_TYPE` - oauth or service-account
- `YT_API_CLIENT_ID` - OAuth client ID
- `YT_API_CLIENT_SECRET` - OAuth client secret
- `YT_API_CREDENTIALS` - Service account JSON path

## Usage Examples

### OAuth Authentication
```bash
# Configure OAuth credentials
cat > ~/.yt-api/config.yaml << EOF
default_auth: oauth
oauth:
  client_id: "YOUR_CLIENT_ID"
  client_secret: "YOUR_CLIENT_SECRET"
EOF

# Login (opens browser)
yt-api auth login

# Check status
yt-api auth status

# Logout
yt-api auth logout
```

### Service Account Authentication
```bash
# Configure service account
cat > ~/.yt-api/config.yaml << EOF
default_auth: service-account
service_account:
  credentials_file: "/path/to/service-account.json"
EOF

# Validate credentials
yt-api auth login

# Check status
yt-api auth status
```

### Using Environment Variables
```bash
# OAuth via environment
export YT_API_AUTH_TYPE=oauth
export YT_API_CLIENT_ID="your-client-id"
export YT_API_CLIENT_SECRET="your-client-secret"
yt-api auth login

# Service account via environment
export YT_API_AUTH_TYPE=service-account
export YT_API_CREDENTIALS="/path/to/service-account.json"
yt-api auth login
```

## Security Features

1. **Token file permissions**: OAuth tokens are stored with 0600 permissions (owner read/write only)
2. **No key exposure**: Service account private keys are never logged or shown in error messages
3. **Credential validation**: Files are validated before attempting authentication
4. **Secure defaults**: OAuth is the default authentication method

## Error Handling

All authentication errors use `ExitAuthError` (exit code 2) and provide:
- Structured JSON output to stdout for parsing
- Human-readable messages to stderr
- Helpful suggestions for resolving issues

Examples:
- Missing OAuth credentials → Suggests config setup
- Invalid service account file → Shows file path and format hint
- Token expired → Suggests re-running `auth login`

## Testing

All components are fully tested:
- `internal/auth/oauth_test.go` - OAuth flow tests
- `internal/auth/service_test.go` - Service account tests
- `internal/auth/manager_test.go` - Manager tests
- `internal/client/youtube_test.go` - Client tests
- `internal/commands/auth_test.go` - Command tests

Run tests:
```bash
go test ./... -v
```

## Files Created/Modified

### New Files
- `internal/auth/oauth.go` - OAuth 2.0 implementation
- `internal/auth/oauth_test.go` - OAuth tests
- `internal/auth/service.go` - Service account implementation
- `internal/auth/service_test.go` - Service account tests
- `internal/auth/manager.go` - Authentication manager
- `internal/auth/manager_test.go` - Manager tests
- `internal/commands/auth.go` - Auth commands
- `internal/commands/auth_test.go` - Auth command tests
- `internal/client/youtube_test.go` - Client tests

### Modified Files
- `internal/auth/auth.go` - Removed placeholder, now empty (can be removed)
- `internal/client/youtube.go` - Implemented Client with YouTube service
- `internal/commands/root.go` - Added auth command

## Next Steps (Phase 3)

Phase 3 will implement core read operations:
- List videos, channels, playlists
- Search functionality
- Get resource details
- Pagination support

The authentication system is now complete and ready to be used by all API operations.
