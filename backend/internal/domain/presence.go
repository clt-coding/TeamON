package domain

// Player statuses. A player picks ONLINE, AWAY, DND (do not disturb) or
// INVISIBLE; others see ONLINE, AWAY, DND or OFFLINE.
const (
	StatusOnline    = "ONLINE"
	StatusAway      = "AWAY"
	StatusDND       = "DND"
	StatusInvisible = "INVISIBLE"
	StatusOffline   = "OFFLINE"
)

// The statuses a player can pick (the database enum presence_status).
var presenceStatuses = []string{StatusOnline, StatusAway, StatusDND, StatusInvisible}

// Presence is what decides a player's status. Chosen is PRIVATE: only the
// player may see that they are INVISIBLE. Everyone else gets Status.
type Presence struct {
	Chosen    string // the status the player picked
	Idle      bool   // no activity in the app for a while
	Connected bool   // the app sent a heartbeat recently
}

// Status is the status other players see. Being idle only turns ONLINE into
// AWAY: a status picked by hand stays as it is.
func (p Presence) Status() string {
	switch {
	case !p.Connected || p.Chosen == StatusInvisible:
		return StatusOffline
	case p.Chosen == StatusOnline && p.Idle:
		return StatusAway
	default:
		return p.Chosen
	}
}

// ParsePresenceStatus checks a status picked by a player ("dnd" → "DND").
// The error is a *FieldError.
func ParsePresenceStatus(s string) (string, error) {
	var v validator
	status := v.requiredEnum("status", s, presenceStatuses)
	if v.err != nil {
		return "", v.err
	}
	return status, nil
}
