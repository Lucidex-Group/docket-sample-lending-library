package library

import (
	"errors"
	"time"
)

// ErrNotInTransit is the refusal to receive a book that was never sent.
var ErrNotInTransit = errors.New("the book is not in transit")

// Transfer is one book sent from one branch to another.
type Transfer struct {
	Title, From, To string
	Sent            time.Time
}

// Transfers keeps the books on their way between branches, and each branch's shelf.
type Transfers struct {
	inTransit map[string]*Transfer
	shelves   map[string]map[string]bool
}

// NewTransfers starts with nothing in transit.
func NewTransfers() *Transfers {
	return &Transfers{inTransit: map[string]*Transfer{}, shelves: map[string]map[string]bool{}}
}

// Send takes a book off its branch's shelf and marks it in transit.
func (t *Transfers) Send(title, from, to string, at time.Time) *Transfer {
	delete(t.shelves[from], title)
	tr := &Transfer{Title: title, From: from, To: to, Sent: at}
	t.inTransit[title] = tr
	return tr
}

// InTransit says whether a book is on its way between branches.
func (t *Transfers) InTransit(title string) bool { return t.inTransit[title] != nil }

// Arrive puts a book in transit on the shelf of the branch it was sent to.
func (t *Transfers) Arrive(title string) error {
	tr := t.inTransit[title]
	if tr == nil {
		return ErrNotInTransit
	}
	delete(t.inTransit, title)
	if t.shelves[tr.To] == nil {
		t.shelves[tr.To] = map[string]bool{}
	}
	t.shelves[tr.To][title] = true
	return nil
}

// OnShelfAt says whether a book is on a branch's shelf.
func (t *Transfers) OnShelfAt(branch, title string) bool { return t.shelves[branch][title] }
