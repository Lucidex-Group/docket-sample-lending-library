package library

import "errors"

// ErrNoSuchCard is the refusal to replace a card that was never issued or is already barred.
var ErrNoSuchCard = errors.New("no card in use has that number")

// Replace bars a lost card at once and issues its holder a new one.
func (c *Cards) Replace(number string) (*Card, error) {
	old, ok := c.byNumber[number]
	if !ok || old.Barred {
		return nil, ErrNoSuchCard
	}
	old.Barred = true
	return c.add(old.Name), nil
}
