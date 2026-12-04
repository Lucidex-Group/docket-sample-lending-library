package library

import "errors"

// ErrCardNotAccepted is the kiosk's refusal of a card it does not know or that is barred.
var ErrCardNotAccepted = errors.New("this card cannot be used here: please see the desk")

// Kiosk is a self-service screen with a card reader.
type Kiosk struct {
	lib    *Library
	cards  *Cards
	member string
}

// NewKiosk sets up a kiosk for a library and its cards.
func NewKiosk(lib *Library, cards *Cards) *Kiosk { return &Kiosk{lib: lib, cards: cards} }

// Scan starts a session for the card scanned.
func (k *Kiosk) Scan(number string) error {
	card, ok := k.cards.Find(number)
	if !ok || card.Barred {
		return ErrCardNotAccepted
	}
	k.member = card.Number
	return nil
}

// Borrow lends a book to the member whose card was scanned, or says plainly why it cannot.
func (k *Kiosk) Borrow(title string) (*Loan, string) {
	if k.member == "" {
		return nil, "Scan your card to begin."
	}
	loan, err := k.lib.Lend(k.member, title)
	switch err {
	case nil:
		return loan, "Borrowed: " + title + ". " + ReceiptLine(loan) + "."
	case ErrAtLimit:
		return nil, "You have 5 books out, the most you can hold. Return one to borrow another."
	default:
		return nil, "This book cannot be borrowed here: please see the desk."
	}
}
