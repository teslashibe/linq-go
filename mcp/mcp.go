// Package linqmcp exposes github.com/teslashibe/linq-go as a set of
// mcptool.Tool values backing a single mcptool.Provider (platform "linq").
//
// Tools:
//   - linq_send_message   text the configured recipient (creates the chat)
//   - linq_send_to_chat    follow-up message to an existing chat id
//   - linq_get_messages    read a chat's messages (delivery/read status)
//
// The send tool deliberately has no recipient argument: it always texts the
// client's configured To number, so a host can lock messaging to a single
// phone (e.g. the signed-in user's own number).
package linqmcp

import "github.com/teslashibe/mcptool"

// Provider implements mcptool.Provider for linq-go. Zero value is ready.
type Provider struct{}

// Platform returns "linq".
func (Provider) Platform() string { return "linq" }

// Tools returns every linq_* tool exposed by this provider.
func (Provider) Tools() []mcptool.Tool { return tools }
