package linqmcp

import (
	"context"

	"github.com/teslashibe/mcptool"
	linq "github.com/teslashibe/linq-go"
)

// SendMessageInput texts the client's configured recipient. There is no
// recipient field by design: sends are locked to the configured To number.
type SendMessageInput struct {
	Text             string `json:"text" jsonschema:"description=Message text. The first message to a recipient must not contain a link/URL.,required"`
	PreferredService string `json:"preferred_service,omitempty" jsonschema:"description=Force delivery protocol: iMessage|SMS|RCS. Empty lets Linq auto-select."`
}

// SendToChatInput posts a follow-up to an existing chat.
type SendToChatInput struct {
	ChatID           string `json:"chat_id" jsonschema:"description=Chat id returned by linq_send_message.,required"`
	Text             string `json:"text" jsonschema:"description=Message text. Links are allowed on follow-ups (not on the first message).,required"`
	PreferredService string `json:"preferred_service,omitempty" jsonschema:"description=Force delivery protocol: iMessage|SMS|RCS."`
}

// GetMessagesInput reads a chat's messages.
type GetMessagesInput struct {
	ChatID string `json:"chat_id" jsonschema:"description=Chat id to read messages from.,required"`
	Limit  int    `json:"limit,omitempty" jsonschema:"description=Max messages to return (most recent first).,minimum=1,maximum=200,default=50"`
	Cursor string `json:"cursor,omitempty" jsonschema:"description=Pagination cursor from a previous response's next_cursor."`
}

func sendMessage(ctx context.Context, c *linq.Client, in SendMessageInput) (any, error) {
	to := c.DefaultTo()
	if to == "" {
		return nil, &mcptool.Error{Code: "not_configured", Message: "no recipient configured for this account"}
	}
	res, err := c.SendMessage(ctx, "", to, in.Text, in.PreferredService)
	if err != nil {
		return nil, wrapErr(err)
	}
	return res, nil
}

func sendToChat(ctx context.Context, c *linq.Client, in SendToChatInput) (any, error) {
	res, err := c.SendToChat(ctx, in.ChatID, in.Text, in.PreferredService)
	if err != nil {
		return nil, wrapErr(err)
	}
	return res, nil
}

func getMessages(ctx context.Context, c *linq.Client, in GetMessagesInput) (any, error) {
	res, err := c.GetMessages(ctx, in.ChatID, in.Limit, in.Cursor)
	if err != nil {
		return nil, wrapErr(err)
	}
	return res, nil
}

var tools = []mcptool.Tool{
	mcptool.Define[*linq.Client, SendMessageInput](
		"linq_send_message",
		"Text the configured recipient (the user's own phone). Creates the chat and returns its id for follow-ups.",
		"SendMessage",
		sendMessage,
	),
	mcptool.Define[*linq.Client, SendToChatInput](
		"linq_send_to_chat",
		"Send a follow-up text to an existing Linq chat by id.",
		"SendToChat",
		sendToChat,
	),
	mcptool.Define[*linq.Client, GetMessagesInput](
		"linq_get_messages",
		"Read recent messages in a Linq chat (text, sender, delivery/read status) for two-way conversations.",
		"GetMessages",
		getMessages,
	),
}
