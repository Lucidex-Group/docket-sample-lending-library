package library

import "testing"

// membership-new-member-gets-a-card
func TestNewMemberGetsACard(t *testing.T) {
	cards := NewCards(1)
	card, err := cards.Issue("Ana Ruiz", true)
	if err != nil {
		t.Fatal(err)
	}
	if card.Number != "LL0000001" {
		t.Fatalf("number: got %s, want LL0000001", card.Number)
	}
	if found, ok := cards.Find(card.Number); !ok || found.Name != "Ana Ruiz" {
		t.Fatal("the card cannot be found by its number")
	}
}

// membership-refused-without-proof-of-address
func TestCardRefusedWithoutProofOfAddress(t *testing.T) {
	if _, err := NewCards(1).Issue("Bo Lund", false); err != ErrNoProofOfAddress {
		t.Fatalf("got %v, want %v", err, ErrNoProofOfAddress)
	}
}
