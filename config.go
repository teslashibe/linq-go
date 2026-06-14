package linq

import "time"

// DefaultBaseURL is the Linq Partner API v3 base.
const DefaultBaseURL = "https://api.linqapp.com/api/partner/v3"

// Config controls client behavior.
type Config struct {
	// APIKey is the Linq bearer token (provisioned by Linq). Required.
	APIKey string
	// BaseURL overrides the API base; empty uses DefaultBaseURL.
	BaseURL string
	// From is the default sender phone number (E.164, e.g. +12223334444). It
	// must be provisioned on the account. Used when SendMessage is called
	// without an explicit from.
	From string
	// To is the default recipient (E.164). When set, the MCP send tool texts
	// this number and ignores any caller-supplied recipient, so a host can
	// lock sends to a single phone (e.g. the signed-in user's own number).
	To string
	// Timeout caps each HTTP request. Default 20s.
	Timeout time.Duration
}

// DefaultConfig returns a config with the production base URL and a sane
// timeout. Set APIKey (and typically From) before use.
func DefaultConfig() Config {
	return Config{BaseURL: DefaultBaseURL, Timeout: 20 * time.Second}
}
