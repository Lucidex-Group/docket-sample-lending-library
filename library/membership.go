package library

import (
	"errors"
	"fmt"
)

// ErrNoProofOfAddress is the refusal of a card to someone who has not shown where they live.
var ErrNoProofOfAddress = errors.New("a card needs proof of address")

// Card is a member's library card.
type Card struct {
	Number string
	Name   string
	Barred bool
}

// Cards issues and keeps the library's cards.
type Cards struct {
	next     int
	byNumber map[string]*Card
}

// NewCards starts numbering cards from first.
func NewCards(first int) *Cards { return &Cards{next: first, byNumber: map[string]*Card{}} }

// Issue gives a new member a card, once their address is proved.
func (c *Cards) Issue(name string, proofOfAddress bool) (*Card, error) {
	if !proofOfAddress {
		return nil, ErrNoProofOfAddress
	}
	return c.add(name), nil
}

func (c *Cards) add(name string) *Card {
	card := &Card{Number: fmt.Sprintf("LL%07d", c.next), Name: name}
	c.next++
	c.byNumber[card.Number] = card
	return card
}

// Find gives the card with a number, if there is one.
func (c *Cards) Find(number string) (*Card, bool) {
	card, ok := c.byNumber[number]
	return card, ok
}
