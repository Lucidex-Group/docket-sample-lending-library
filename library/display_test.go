package library

import "testing"

// kiosk-large-text-stays-for-the-session
func TestLargeTextStaysForTheSession(t *testing.T) {
	var d Display
	d.ToggleLargeText()
	if !d.LargeText {
		t.Fatal("large text did not come on")
	}
	d.EndSession()
	if d.LargeText {
		t.Fatal("large text stayed on for the next member")
	}
}
