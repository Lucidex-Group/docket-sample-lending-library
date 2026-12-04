package library

import (
	"errors"
	"strings"
)

// ErrWaiveNeedsReason is the refusal to waive a fine without saying why.
var ErrWaiveNeedsReason = errors.New("say why the fine is waived")

// Waive clears a fine, in cents, once a reason is given.
func Waive(balance int, reason string) (int, error) {
	if strings.TrimSpace(reason) == "" {
		return balance, ErrWaiveNeedsReason
	}
	return 0, nil
}
