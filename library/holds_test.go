package library

import (
	"testing"
	"time"
)

var holdDay = time.Date(2026, 12, 2, 10, 0, 0, 0, time.Local)

// holds-held-book-waits-seven-days
func TestAHeldBookWaitsSevenDays(t *testing.T) {
	hold := NewHoldShelf().Put("Dune", "ana", holdDay)
	if want := holdDay.AddDate(0, 0, 7); !hold.Until.Equal(want) {
		t.Fatalf("until: got %s, want %s", hold.Until, want)
	}
}

// holds-picked-up-hold-becomes-a-loan
func TestAPickedUpHoldBecomesALoan(t *testing.T) {
	l := New(func() time.Time { return holdDay.AddDate(0, 0, 3) })
	shelf := NewHoldShelf()
	shelf.Put("Dune", "ana", holdDay)
	if _, err := shelf.PickUp(l, "Dune", "bo"); err != ErrNotYourHold {
		t.Fatalf("handed to the wrong member: %v", err)
	}
	if _, err := shelf.PickUp(l, "Dune", "ana"); err != nil {
		t.Fatal(err)
	}
	if l.OnLoan("ana") != 1 {
		t.Fatal("the hold did not become a loan")
	}
}
