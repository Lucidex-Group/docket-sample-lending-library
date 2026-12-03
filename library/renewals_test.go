package library

import (
	"testing"
	"time"
)

var renewalsDay = time.Date(2026, 11, 25, 9, 0, 0, 0, time.Local)

// renewals-renewing-a-loan-before-it-is-due
func TestRenewingALoanBeforeItIsDue(t *testing.T) {
	now := renewalsDay
	l := New(func() time.Time { return now }, "Dune")
	if _, err := l.Lend("ana", "Dune"); err != nil {
		t.Fatal(err)
	}
	now = renewalsDay.AddDate(0, 0, LoanDays-3)
	due, err := l.Renew("Dune")
	if err != nil {
		t.Fatal(err)
	}
	if want := now.AddDate(0, 0, 21); !due.Equal(want) {
		t.Fatalf("due: got %s, want %s", due, want)
	}
}

// renewals-refused-when-someone-is-waiting
func TestRenewalRefusedWhenSomeoneIsWaiting(t *testing.T) {
	l := New(func() time.Time { return renewalsDay }, "Dune")
	if _, err := l.Lend("ana", "Dune"); err != nil {
		t.Fatal(err)
	}
	l.queues["Dune"] = []string{"bo"}
	if _, err := l.Renew("Dune"); err != ErrSomeoneWaiting {
		t.Fatalf("got %v, want %v", err, ErrSomeoneWaiting)
	}
}
