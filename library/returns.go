package library

import (
	"errors"
	"fmt"
)

// FinePerDay is the fine for each day a book is late, in cents.
const FinePerDay = 25

// ErrNotOnLoan is the refusal to return a book that is not out.
var ErrNotOnLoan = errors.New("the book is not on loan")

// Return closes the loan of a book, puts it back on the shelf and gives the fine in cents.
func (l *Library) Return(title string) (int, error) {
	loan, ok := l.loans[title]
	if !ok {
		return 0, ErrNotOnLoan
	}
	delete(l.loans, title)
	l.shelf[title] = true
	late := int(l.Today().Sub(loan.Due).Hours() / 24)
	if late <= 0 {
		return 0, nil
	}
	return late * FinePerDay, nil
}

// FormatFine writes a fine in cents as dollars.
func FormatFine(cents int) string { return fmt.Sprintf("$%d.%02d", cents/100, cents%100) }
