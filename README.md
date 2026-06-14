# linq-go

A small Go client + MCP provider for the [Linq Partner API](https://docs.linqapp.com),
for sending iMessage / RCS / SMS from numbers provisioned on a Linq account.

Read-and-send only, focused on what a per-user assistant needs:

- `SendMessage(from, to, text, preferredService)` — create a chat and send the first message
- `SendToChat(chatID, text, preferredService)` — follow-up to an existing chat
- `GetMessages(chatID, limit, cursor)` — read a chat's messages

## Auth

Bearer token (`Config.APIKey`), provisioned by Linq. The token determines which
`from` numbers and quotas are available.

```go
c, _ := linq.New(linq.Config{APIKey: os.Getenv("LINQ_API_KEY"), From: "+12223334444"})
res, _ := c.SendMessage(ctx, "", "+15556667777", "Hello from Linq!", "")
fmt.Println(res.ChatID)
```

## MCP

`mcp.Provider{}` (platform `linq`) exposes `linq_send_message`,
`linq_send_to_chat`, and `linq_get_messages`. The send tool has no recipient
argument: it always texts the client's configured `To` number, so a host can
lock messaging to a single phone (e.g. the signed-in user's own number).

## Notes

- The first message to a recipient must not contain a link (Linq rule); send
  the link as a follow-up.
- Requires a Linq account with a provisioned phone number.
