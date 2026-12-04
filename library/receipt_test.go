package library

import (
	"testing"
	"time"
)

// borrowing-receipt-shows-the-local-due-date
func TestReceiptShowsTheLocalDueDate(t *testing.T) {
	evening := time.Date(2026, 11, 30, 19, 45, 0, 0, time.FixedZone("library", -5*3600))
	l := New(func() time.Time { return evening }, "Dune")
	loan, err := l.Lend("ana", "Dune")
	if err != nil {
		t.Fatal(err)
	}
	if got, want := ReceiptLine(loan), "Due back Monday, December 21, 2026"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}
