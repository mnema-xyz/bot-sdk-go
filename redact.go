package mnema

import (
	"fmt"
	"log/slog"
)

// The bot token must never reach a log through fmt. fmt cannot call methods
// on unexported fields, so a redacting type for the token alone would not
// help; the structs that hold it implement fmt.Formatter themselves and print
// no field that carries it.

const redacted = "[redacted]"

// Format implements fmt.Formatter: every verb prints the options with Token
// replaced, so %v, %+v and %#v of an Options never show the bot token.
func (o Options) Format(f fmt.State, _ rune) {
	_, _ = fmt.Fprintf(f, "mnema.Options{BaseURL:%q, Token:%s}", o.BaseURL, redacted)
}

// LogValue implements slog.LogValuer so a logged Options carries no token.
func (o Options) LogValue() slog.Value {
	return slog.GroupValue(slog.String("BaseURL", o.BaseURL), slog.String("Token", redacted))
}

// Format implements fmt.Formatter (value receiver, so a dereferenced or
// embedded REST is covered too) so the REST client's bot token is never
// printed by any fmt verb.
func (r REST) Format(f fmt.State, _ rune) {
	_, _ = fmt.Fprintf(f, "mnema.REST{baseURL:%q, token:%s}", r.baseURL, redacted)
}

// Format implements fmt.Formatter so the client's bot token is never printed
// by any fmt verb.
func (c *Client) Format(f fmt.State, _ rune) {
	if c == nil {
		_, _ = fmt.Fprint(f, "<nil>")
		return
	}
	_, _ = fmt.Fprintf(f, "mnema.Client{opts:%v}", c.opts)
}
