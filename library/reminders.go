package library

import (
	"fmt"
	"sort"
)

// ReminderDays is how many days before a loan is due its reminder is sent.
const ReminderDays = 2

// SendReminders sends a message for every loan due in ReminderDays, and gives how many were sent.
func (l *Library) SendReminders() int {
	day := l.Today().AddDate(0, 0, ReminderDays).Format("2006-01-02")
	titles := make([]string, 0, len(l.loans))
	for title := range l.loans {
		titles = append(titles, title)
	}
	sort.Strings(titles)
	n := 0
	for _, title := range titles {
		loan := l.loans[title]
		if loan.Due.Format("2006-01-02") != day {
			continue
		}
		l.messages = append(l.messages, fmt.Sprintf("%s: %s is due on %s. Renew it from the self-service screen.", loan.Member, title, loan.Due.Format("Monday, January 2")))
		n++
	}
	return n
}
