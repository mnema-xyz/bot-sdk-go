package mnema

import (
	"context"
	"strings"
	"testing"
)

func TestPresenceKeepsItsOwnCopyOfTheActivity(t *testing.T) {
	act := &Activity{Name: "chess", Type: ActivityPlaying}
	c, err := New(Options{BaseURL: "https://talk.example.org", Token: testToken, Presence: &Presence{Status: StatusOnline, Activity: act}})
	if err != nil {
		t.Fatal(err)
	}
	act.Name = "changed"
	if got := c.currentPresence().wire().Activities[0].Name; got != "chess" {
		t.Fatalf("stored activity = %q after the caller changed the original", got)
	}
	stop := make(chan struct{})
	go func() {
		for {
			select {
			case <-stop:
				return
			default:
				_ = c.currentPresence().wire()
			}
		}
	}()
	defer close(stop)
	next := &Activity{Name: "later", Type: ActivityWatching}
	if err := c.SetPresence(context.Background(), Presence{Status: StatusDND, Activity: next}); err != nil {
		t.Fatal(err)
	}
	for range 100 {
		next.Name = "mutated"
		_ = c.currentPresence().wire()
	}
	w := c.currentPresence().wire()
	if w.Status != StatusDND || len(w.Activities) != 1 || w.Activities[0].Name != "later" {
		t.Fatalf("stored presence = %+v", w)
	}
}

func TestActivityTextIsCutToWhatTheServerKeeps(t *testing.T) {
	name := strings.Repeat("é", 80)
	state := strings.Repeat("y", 80)
	w := Presence{Status: StatusOnline, Activity: &Activity{Name: name, State: state, Type: ActivityCustom}}.wire()
	if len(w.Activities) != 1 {
		t.Fatalf("activities = %d", len(w.Activities))
	}
	got := w.Activities[0]
	if got.Name != strings.Repeat("é", 64) || got.State != strings.Repeat("y", 64) {
		t.Fatalf("name %q (%d runes), state %q (%d runes)", got.Name, runes(got.Name), got.State, runes(got.State))
	}
	short := Presence{Status: StatusOnline, Activity: &Activity{Name: "ok", Type: ActivityPlaying}}.wire()
	if short.Activities[0].Name != "ok" || short.Activities[0].State != "" {
		t.Fatalf("short activity = %+v", short.Activities[0])
	}
}
