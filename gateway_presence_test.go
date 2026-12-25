package mnema

import (
	"context"
	"encoding/json"
	"testing"
)

func TestSetPresenceAfterResumeIsSent(t *testing.T) {
	g := newFakeGateway(t, 60000)
	c := g.client(t, Options{Intents: IntentGuilds})
	ready, resumed := make(chan struct{}, 1), make(chan struct{}, 1)
	c.OnReady(func(context.Context, *Ready) { ready <- struct{}{} })
	c.OnResumed(func(context.Context) { resumed <- struct{}{} })
	runClient(t, c)
	fc := g.next(t)
	fc.expect(t, opIdentify)
	if err := c.SetPresence(context.Background(), Presence{Status: StatusDND}); err != nil {
		t.Fatal(err)
	}
	fc.ready(t, "s-1")
	fc.expect(t, opPresenceUpdate)
	waitFor(t, ready, "READY")
	fc.closeWith(t, 1006, "")
	fc2 := g.next(t)
	fc2.expect(t, opResume)
	fc2.dispatch(t, 2, "RESUMED", map[string]any{})
	fc2.expect(t, opPresenceUpdate)
	waitFor(t, resumed, "RESUMED")
	if err := c.SetPresence(context.Background(), Presence{Status: StatusIdle}); err != nil {
		t.Fatal(err)
	}
	f := fc2.expect(t, opPresenceUpdate)
	var body presenceWire
	if json.Unmarshal(f.D, &body) != nil || body.Status != StatusIdle {
		t.Fatalf("presence after RESUMED = %s", f.D)
	}
}

func TestUnchangedPresenceIsNotSentAgain(t *testing.T) {
	g := newFakeGateway(t, 30)
	c := g.client(t, Options{Intents: IntentGuilds, Presence: &Presence{Status: StatusOnline}})
	runClient(t, c)
	fc := g.next(t)
	f := fc.expect(t, opIdentify)
	var body struct {
		Presence *presenceWire `json:"presence"`
	}
	if json.Unmarshal(f.D, &body) != nil || body.Presence == nil || body.Presence.Status != StatusOnline {
		t.Fatalf("identify presence = %+v", body.Presence)
	}
	fc.ready(t, "s-1")
	fc.expect(t, opHeartbeat)
}
