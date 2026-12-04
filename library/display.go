package library

// Display is what a kiosk's screen shows for one member's session.
type Display struct {
	LargeText bool
}

// ToggleLargeText switches large, high-contrast text on or off for the session.
func (d *Display) ToggleLargeText() { d.LargeText = !d.LargeText }

// EndSession returns the screen to its usual text for the next member.
func (d *Display) EndSession() { d.LargeText = false }
