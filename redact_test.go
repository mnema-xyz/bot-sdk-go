package mnema

import (
	"bytes"
	"fmt"
	"log/slog"
	"reflect"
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
		things["restval "+v] = fmt.Sprintf(v, *c.REST)
		things["restvalfield "+v] = fmt.Sprintf(v, struct{ R REST }{*c.REST})
		things["restslice "+v] = fmt.Sprintf(v, []REST{*c.REST})
		things["restmap "+v] = fmt.Sprintf(v, map[string]REST{"a": *c.REST})
		things["optslice "+v] = fmt.Sprintf(v, []Options{o})
		things["clientstruct "+v] = fmt.Sprintf(v, reflect.ValueOf(c).Elem().Interface())
		things["clientval "+v] = fmt.Sprintf(v, struct{ C *Client }{c})
	}
	for name, s := range things {
		if strings.Contains(s, tok) {
			t.Errorf("%s leaks the bot token: %s", name, s)
		}
	}
}
