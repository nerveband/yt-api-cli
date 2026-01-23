package output

// Exit codes for the CLI
const (
	ExitSuccess      = 0 // Success
	ExitGeneralError = 1 // General error
	ExitAuthError    = 2 // Authentication error
	ExitAPIError     = 3 // API error (quota, permissions, etc.)
	ExitInputError   = 4 // Input error (bad flags, missing params)
)
