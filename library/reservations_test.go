package library

import (
	"testing"
	"time"
)

func reservingDay() time.Time { return time.Date(2026, 11, 24, 10, 0, 0, 0, time.Local) }

// borrowing-reserving-a-book-out-on-loan
func TestReservingABookOutOnLoan(t *testing.T) {
	l := New(reservingDay, "Dune")
	if _, err := l.Lend("bo", "Dune"); err != nil {
		t.Fatal(err)
	}
	place, err := l.Reserve("ana", "Dune")
	if err != nil || place != 1 {
		t.Fatalf("got place %d, %v; want 1", place, err)
	}
	delete(l.loans, "Dune")
	if !l.NotifyQueue("Dune") {
		t.Fatal("no message was sent")
	}
	if m := l.Messages(); len(m) != 1 || m[0] != "ana: Dune is back and held for you at the desk." {
		t.Fatalf("messages: %q", m)
	}
}

func TestReservingABookOnTheShelfIsRefused(t *testing.T) {
	l := New(reservingDay, "Dune")
	if _, err := l.Reserve("ana", "Dune"); err != ErrOnShelf {
		t.Fatalf("got %v, want %v", err, ErrOnShelf)
	}
}
