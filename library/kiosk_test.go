package library

import (
	"strings"
	"testing"
	"time"
)

func kioskDay() time.Time { return time.Date(2026, 12, 3, 11, 0, 0, 0, time.Local) }

// kiosk-borrow-with-card-scan
func TestBorrowWithACardScan(t *testing.T) {
	cards := NewCards(7)
	card, _ := cards.Issue("Ana Ruiz", true)
	k := NewKiosk(New(kioskDay, "Dune"), cards)
	if err := k.Scan(card.Number); err != nil {
		t.Fatal(err)
	}
	if loan, msg := k.Borrow("Dune"); loan == nil || !strings.HasPrefix(msg, "Borrowed: Dune.") {
		t.Fatalf("got %v, %q", loan, msg)
	}
}

// kiosk-refused-at-the-limit-shows-why
func TestKioskRefusalAtTheLimitSaysWhy(t *testing.T) {
	cards := NewCards(7)
	card, _ := cards.Issue("Ana Ruiz", true)
	k := NewKiosk(New(kioskDay, "A", "B", "C", "D", "E", "F"), cards)
	_ = k.Scan(card.Number)
	for _, title := range []string{"A", "B", "C", "D", "E"} {
		if loan, msg := k.Borrow(title); loan == nil {
			t.Fatal(msg)
		}
	}
	if _, msg := k.Borrow("F"); !strings.Contains(msg, "the most you can hold") {
		t.Fatalf("message: %q", msg)
	}
}
