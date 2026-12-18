package mnema

import (
	"bytes"
	"fmt"
	"log/slog"
	"strings"
	"testing"
)

func TestBotTokenNeverPrinted(t *testing.T) {
	const tok = "mnb_supersecrettoken"
	o := Options{BaseURL: "https://talk.example.org", Token: tok}
	c, err := New(o)
	if err != nil {
		t.Fatal(err)
	}
	var logbuf bytes.Buffer
	slog.New(slog.NewJSONHandler(&logbuf, nil)).Info("x", "opts", o)
	things := map[string]string{"log": logbuf.String()}
	for _, v := range []string{"%v", "%+v", "%#v", "%s", "%d"} {
		things["options "+v] = fmt.Sprintf(v, o)
		things["optionsptr "+v] = fmt.Sprintf(v, &o)
		things["rest "+v] = fmt.Sprintf(v, c.REST)
		things["client "+v] = fmt.Sprintf(v, c)
		things["clientval "+v] = fmt.Sprintf(v, struct{ C *Client }{c})
	}
	for name, s := range things {
		if strings.Contains(s, tok) {
			t.Errorf("%s leaks the bot token: %s", name, s)
		}
	}
}
