package linq

// Part is one message part. Only text and link parts are modeled here; a link
// part must be the only part in a message (Linq rule).
type Part struct {
	Type  string `json:"type"`            // "text" or "link"
	Value string `json:"value"`           // text content or URL
}

// messageContent is the nested "message" object in send requests.
type messageContent struct {
	Parts            []Part  `json:"parts"`
	IdempotencyKey   string  `json:"idempotency_key,omitempty"`
	PreferredService string  `json:"preferred_service,omitempty"` // iMessage|SMS|RCS
	ReplyTo          *replyTo `json:"reply_to,omitempty"`
}

type replyTo struct {
	MessageID string `json:"message_id"`
	PartIndex *int   `json:"part_index,omitempty"`
}

// createChatRequest is the POST /v3/chats body.
type createChatRequest struct {
	From    string         `json:"from"`
	To      []string       `json:"to"`
	Message messageContent `json:"message"`
}

// sendMessageRequest is the POST /v3/chats/{id}/messages body.
type sendMessageRequest struct {
	Message messageContent `json:"message"`
}

// SendResult is the normalized outcome of a send.
type SendResult struct {
	ChatID    string `json:"chat_id"`
	MessageID string `json:"message_id"`
	Service   string `json:"service,omitempty"`
}

// Message is one message in a chat (read view).
type Message struct {
	ID             string `json:"id"`
	ChatID         string `json:"chat_id"`
	Parts          []Part `json:"parts"`
	DeliveryStatus string `json:"delivery_status,omitempty"`
	IsFromMe       bool   `json:"is_from_me"`
	IsRead         bool   `json:"is_read"`
	CreatedAt      string `json:"created_at,omitempty"`
	SentAt         string `json:"sent_at,omitempty"`
}

// Messages is a page of chat messages.
type Messages struct {
	Messages   []Message `json:"messages"`
	NextCursor string    `json:"next_cursor,omitempty"`
}

// raw response shapes (lenient): create-chat returns {id,last_message},
// send-to-chat returns {chat_id,message}.
type chatResponse struct {
	ID          string `json:"id"`
	ChatID      string `json:"chat_id"`
	LastMessage *struct {
		ID      string `json:"id"`
		Service string `json:"service"`
	} `json:"last_message"`
	Message *struct {
		ID      string `json:"id"`
		Service string `json:"service"`
	} `json:"message"`
}
