package library

import (
	"errors"
	"time"
)

// HoldDays is how long a held book waits on the hold shelf.
const HoldDays = 7

// ErrNotYourHold is the refusal to hand a held book to anyone but the member it is held for.
var ErrNotYourHold = errors.New("the book is held for another member")

// ErrHoldExpired is the refusal to hand over a book whose hold has run out.
var ErrHoldExpired = errors.New("the hold has expired")

// Hold is a book kept on the hold shelf for one member.
type Hold struct {
	Title, Member string
	Until         time.Time
}

// HoldShelf keeps the books held for members.
type HoldShelf struct{ holds map[string]*Hold }

// NewHoldShelf starts with an empty shelf.
func NewHoldShelf() *HoldShelf { return &HoldShelf{holds: map[string]*Hold{}} }

// Put holds a book for a member for HoldDays from today.
func (h *HoldShelf) Put(title, member string, today time.Time) *Hold {
	hold := &Hold{Title: title, Member: member, Until: today.AddDate(0, 0, HoldDays)}
	h.holds[title] = hold
	return hold
}

// PickUp hands a held book to its member as a loan.
func (h *HoldShelf) PickUp(l *Library, title, member string) (*Loan, error) {
	hold := h.holds[title]
	if hold == nil || hold.Member != member {
		return nil, ErrNotYourHold
	}
	if l.Today().After(hold.Until) {
		return nil, ErrHoldExpired
	}
	delete(h.holds, title)
	l.shelf[title] = true
	return l.Lend(member, title)
}
