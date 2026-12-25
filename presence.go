package mnema

import (
	"context"
	"fmt"
)

// ActivityType is the kind of a bot's activity.
type ActivityType int

// The activity types the server accepts (streaming, 1, is refused).
const (
	ActivityPlaying   ActivityType = 0
	ActivityListening ActivityType = 2
	ActivityWatching  ActivityType = 3
	ActivityCustom    ActivityType = 4
	ActivityCompeting ActivityType = 5
)

// The statuses of a bot.
const (
	StatusOnline    = "online"
	StatusIdle      = "idle"
	StatusDND       = "dnd"
	StatusInvisible = "invisible"
)

// Presence is the bot's status and optional activity.
type Presence struct {
	// Status is online, idle, dnd or invisible (offline is an alias of
	// invisible).
	Status   string
	Activity *Activity
}

// Activity is what the bot is doing ("Playing chess"). A custom activity
// (type 4) shows State, or Name when State is empty. The SDK sends at most
// 64 characters of Name and of State, which is what the server keeps. The
// presence stored on the client stays as it was set.
type Activity struct {
	Name  string       `json:"name"`
	Type  ActivityType `json:"type"`
	State string       `json:"state,omitempty"`
}

// Validate checks the status and the activity type.
func (p Presence) Validate() error {
	switch p.Status {
	case StatusOnline, StatusIdle, StatusDND, StatusInvisible, "offline":
	default:
		return fmt.Errorf("mnema: presence status %q, want online, idle, dnd or invisible", p.Status)
	}
	if p.Activity == nil {
		return nil
	}
	switch p.Activity.Type {
	case ActivityPlaying, ActivityListening, ActivityWatching, ActivityCustom, ActivityCompeting:
		return nil
	default:
		return fmt.Errorf("mnema: activity type %d is not offered (streaming needs a URL and is refused)", p.Activity.Type)
	}
}

type presenceWire struct {
	Since      *int64     `json:"since"`
	AFK        bool       `json:"afk"`
	Status     string     `json:"status"`
	Activities []Activity `json:"activities"`
}

// maxActivityRunes is the activity text Talk keeps (MaxActivityLen).
const maxActivityRunes = 64

func (p Presence) wire() presenceWire {
	w := presenceWire{Status: p.Status, Activities: []Activity{}}
	if p.Activity == nil {
		return w
	}
	a := *p.Activity
	a.Name = cutRunes(a.Name, maxActivityRunes)
	a.State = cutRunes(a.State, maxActivityRunes)
	w.Activities = append(w.Activities, a)
	return w
}

// cutRunes returns the first n runes of s. A shorter string is unchanged,
// and the cut never falls in the middle of a character.
func cutRunes(s string, n int) string {
	i := 0
	for k := range s {
		if i == n {
			return s[:k]
		}
		i++
	}
	return s
}

// clonePresence copies p and its activity, so a caller who keeps the
// original pointers and changes them does not race the gateway.
func clonePresence(p *Presence) *Presence {
	if p == nil {
		return nil
	}
	c := *p
	if p.Activity != nil {
		a := *p.Activity
		c.Activity = &a
	}
	return &c
}

// SetPresence sets the bot's status and activity (gateway op 3). While no
// connection is authenticated it is kept and sent with the next IDENTIFY or
// after the next RESUME. Op 3 before that is not sent: the server closes it
// with 4003 while it has no session. The server applies at most 5 updates
// per 60 seconds and drops further ones without an error.
func (c *Client) SetPresence(ctx context.Context, p Presence) error {
	if err := p.Validate(); err != nil {
		return err
	}
	cn, wire, ok := c.stagePresence(p)
	if !ok {
		return nil
	}
	return cn.send(ctx, opPresenceUpdate, wire)
}

// stagePresence stores p. ok is false until the session is authenticated.
func (c *Client) stagePresence(p Presence) (*conn, presenceWire, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.presence = clonePresence(&p)
	if c.conn == nil || !c.conn.authenticated.Load() {
		return nil, presenceWire{}, false
	}
	c.sentPresence = clonePresence(c.presence)
	return c.conn, c.presence.wire(), true
}

// takePresence marks the current presence as sent and returns its wire form.
func (c *Client) takePresence() (presenceWire, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.sentPresence = clonePresence(c.presence)
	if c.presence == nil {
		return presenceWire{}, false
	}
	return c.presence.wire(), true
}

// presenceSinceIdentify is a presence stored after the last takePresence.
func (c *Client) presenceSinceIdentify() (presenceWire, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.presence == nil || samePresence(c.presence, c.sentPresence) {
		return presenceWire{}, false
	}
	c.sentPresence = clonePresence(c.presence)
	return c.presence.wire(), true
}

func samePresence(a, b *Presence) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	if a.Status != b.Status || (a.Activity == nil) != (b.Activity == nil) {
		return false
	}
	if a.Activity == nil {
		return true
	}
	return *a.Activity == *b.Activity
}

func (c *Client) currentPresence() *Presence {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.presence
}
