package library

import (
	"testing"
	"time"
)

var returnsDay = time.Date(2026, 11, 2, 10, 0, 0, 0, time.Local)

// returns-returning-a-book-closes-the-loan
func TestReturningABookClosesTheLoan(t *testing.T) {
	l := New(func() time.Time { return returnsDay }, "The Hobbit")
	if _, err := l.Lend("ana", "The Hobbit"); err != nil {
		t.Fatal(err)
	}
	if _, err := l.Return("The Hobbit"); err != nil {
		t.Fatal(err)
	}
	if l.OnLoan("ana") != 0 || !l.OnShelf("The Hobbit") {
		t.Fatal("the loan is still open")
	}
}

// returns-a-late-return-shows-the-fine
func TestALateReturnShowsTheFine(t *testing.T) {
	now := returnsDay
	l := New(func() time.Time { return now }, "Dune")
	if _, err := l.Lend("ana", "Dune"); err != nil {
		t.Fatal(err)
	}
	now = returnsDay.AddDate(0, 0, LoanDays+4)
	fine, err := l.Return("Dune")
	if err != nil {
		t.Fatal(err)
	}
	if got := FormatFine(fine); got != "$1.00" {
		t.Fatalf("fine: got %s, want $1.00", got)
	}
}
