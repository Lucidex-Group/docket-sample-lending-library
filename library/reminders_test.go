package library

import (
	"strings"
	"testing"
	"time"
)

var remindersDay = time.Date(2026, 11, 26, 8, 0, 0, 0, time.Local)

// renewals-reminder-two-days-before-it-is-due
func TestAReminderTwoDaysBeforeItIsDue(t *testing.T) {
	now := remindersDay
	l := New(func() time.Time { return now }, "Dune")
	if _, err := l.Lend("ana", "Dune"); err != nil {
		t.Fatal(err)
	}
	now = remindersDay.AddDate(0, 0, LoanDays-ReminderDays)
	if n := l.SendReminders(); n != 1 {
		t.Fatalf("reminders sent: got %d, want 1", n)
	}
	m := l.Messages()[0]
	if !strings.Contains(m, "Dune is due on") || !strings.Contains(m, "Renew it") {
		t.Fatalf("message: %q", m)
	}
	// The renewal the reminder offers works, and moves the next reminder with the new due date.
	if _, err := l.Renew("Dune"); err != nil {
		t.Fatal(err)
	}
	if n := l.SendReminders(); n != 0 {
		t.Fatalf("a reminder was sent for the old due date")
	}
}
