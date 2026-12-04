package library

import "testing"

// membership-lost-card-is-barred
func TestALostCardIsBarred(t *testing.T) {
	cards := NewCards(40)
	lost, _ := cards.Issue("Ana Ruiz", true)
	card, err := cards.Replace(lost.Number)
	if err != nil {
		t.Fatal(err)
	}
	if !lost.Barred || card.Barred || card.Number == lost.Number {
		t.Fatalf("lost %+v, new %+v", lost, card)
	}
	if _, err := cards.Replace(lost.Number); err != ErrNoSuchCard {
		t.Fatalf("a barred card was replaced again: %v", err)
	}
}
