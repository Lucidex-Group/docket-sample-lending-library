// Package library keeps the loans, reservations and fines of a neighborhood library.
package library

import "time"

// LoanLimit is how many books a member may hold at once.
const LoanLimit = 5

// LoanDays is how long a loan lasts.
const LoanDays = 21

// Loan is one book lent to one member.
type Loan struct {
	Member string
	Title  string
	Due    time.Time
}

// Library holds what is on the shelf, what is out, and who is waiting for what.
type Library struct {
	Today    func() time.Time
	shelf    map[string]bool
	loans    map[string]*Loan
	queues   map[string][]string
	messages []string
}

// New makes a library with the given titles on the shelf.
func New(today func() time.Time, titles ...string) *Library {
	l := &Library{Today: today, shelf: map[string]bool{}, loans: map[string]*Loan{}, queues: map[string][]string{}}
	for _, t := range titles {
		l.shelf[t] = true
	}
	return l
}

// OnLoan counts the books a member holds.
func (l *Library) OnLoan(member string) int {
	n := 0
	for _, loan := range l.loans {
		if loan.Member == member {
			n++
		}
	}
	return n
}

// OnShelf says whether a title is on the shelf.
func (l *Library) OnShelf(title string) bool { return l.shelf[title] }

// Messages gives the messages sent to members, oldest first.
func (l *Library) Messages() []string { return append([]string(nil), l.messages...) }
