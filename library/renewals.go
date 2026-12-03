package library

import (
	"errors"
	"time"
)

// ErrSomeoneWaiting is the refusal to renew a loan of a book another member has reserved.
var ErrSomeoneWaiting = errors.New("someone is waiting for the book")

// ErrNoLoan is the refusal to renew a book that is not on loan.
var ErrNoLoan = errors.New("the book is not on loan")

// Renew gives a loan another LoanDays from today, unless someone is waiting for the book.
func (l *Library) Renew(title string) (time.Time, error) {
	loan, ok := l.loans[title]
	if !ok {
		return time.Time{}, ErrNoLoan
	}
	if len(l.queues[title]) > 0 {
		return loan.Due, ErrSomeoneWaiting
	}
	loan.Due = l.Today().AddDate(0, 0, LoanDays)
	return loan.Due, nil
}
