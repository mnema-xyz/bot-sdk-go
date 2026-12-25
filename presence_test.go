package mnema

import (
	"context"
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
