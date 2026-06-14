package linq

import "fmt"

// Stable error codes surfaced by the client. Hosts (e.g. an MCP wrapper) can
// switch on these without string matching.
const (
	ErrConfig        = "linq_config"        // missing/invalid client configuration
	ErrInvalidInput  = "linq_invalid_input" // bad argument (empty text, no recipient, ...)
	ErrUnauthorized  = "linq_unauthorized"  // 401/403 from the API (bad token / not permitted)
	ErrRateLimited   = "linq_rate_limited"  // 429
	ErrUpstream      = "linq_upstream"      // non-2xx from the API
	ErrTransport     = "linq_transport"     // network / decode failure
)

// Error is a structured client error carrying a stable Code.
type Error struct {
	Code    string
	Message string
}

func (e *Error) Error() string { return fmt.Sprintf("%s: %s", e.Code, e.Message) }
