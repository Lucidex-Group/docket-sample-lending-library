package library

import (
	"testing"
	"time"
)

var transferDay = time.Date(2026, 12, 1, 9, 0, 0, 0, time.Local)

// transfers-a-book-is-sent-and-marked-in-transit
func TestABookIsSentAndMarkedInTransit(t *testing.T) {
	tr := NewTransfers()
	tr.Send("Dune", "Central", "Eastside", transferDay)
	if !tr.InTransit("Dune") || tr.OnShelfAt("Central", "Dune") {
		t.Fatal("the book is not marked in transit")
	}
}

// transfers-arrival-puts-it-on-the-shelf
func TestArrivalPutsItOnTheShelf(t *testing.T) {
	tr := NewTransfers()
	tr.Send("Dune", "Central", "Eastside", transferDay)
	if err := tr.Arrive("Dune"); err != nil {
		t.Fatal(err)
	}
	if tr.InTransit("Dune") || !tr.OnShelfAt("Eastside", "Dune") {
		t.Fatal("the book is not on the Eastside shelf")
	}
	if err := tr.Arrive("Dune"); err != ErrNotInTransit {
		t.Fatalf("a book received twice: %v", err)
	}
}
