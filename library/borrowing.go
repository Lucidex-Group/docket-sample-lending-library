package library

import "errors"

// ErrAtLimit is the refusal of a loan to a member who holds LoanLimit books.
var ErrAtLimit = errors.New("the member is at the limit of five")

// ErrNotOnShelf is the refusal of a loan of a book that is not on the shelf.
var ErrNotOnShelf = errors.New("the book is not on the shelf")

// Lend lends a book on the shelf to a member, due LoanDays from today.
func (l *Library) Lend(member, title string) (*Loan, error) {
	if l.OnLoan(member) >= LoanLimit {
		return nil, ErrAtLimit
	}
	if !l.shelf[title] {
		return nil, ErrNotOnShelf
	}
	delete(l.shelf, title)
	loan := &Loan{Member: member, Title: title, Due: l.Today().UTC().AddDate(0, 0, LoanDays)}
	l.loans[title] = loan
	return loan, nil
}
