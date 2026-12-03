package library

import "errors"

// ErrOnShelf is the refusal to reserve a book that can be borrowed now.
var ErrOnShelf = errors.New("the book is on the shelf: borrow it")

// Reserve puts a member in the queue for a book that is out on loan, and gives their place.
func (l *Library) Reserve(member, title string) (int, error) {
	if l.shelf[title] {
		return 0, ErrOnShelf
	}
	l.queues[title] = append(l.queues[title], member)
	return len(l.queues[title]), nil
}

// NotifyQueue tells the first member waiting for a book that has come back that it is held for them.
func (l *Library) NotifyQueue(title string) bool {
	q := l.queues[title]
	if len(q) == 0 || l.loans[title] != nil {
		return false
	}
	l.messages = append(l.messages, q[0]+": "+title+" is back and held for you at the desk.")
	return true
}
