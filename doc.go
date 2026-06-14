// Package linq is a small Go client for the Linq Partner API
// (https://docs.linqapp.com), which sends iMessage / RCS / SMS messages from
// numbers provisioned on a Linq account.
//
// The client is intentionally read-and-send only and focused on the surface a
// per-user assistant needs: create a chat and send the first message, send
// follow-ups to an existing chat, and read a chat's messages. Authentication
// is a bearer token (Config.APIKey). A default From number and a default To
// recipient may be configured so a host that texts one fixed recipient (e.g.
// the signed-in user's own phone) need not pass them on every call.
package linq
