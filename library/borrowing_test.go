package library

import (
	"testing"
	"time"
)

func borrowingDay() time.Time {
	return time.Date(2026, 11, 23, 23, 30, 0, 0, time.FixedZone("library", -5*3600))
}

// borrowing-a-book-on-the-shelf
func TestBorrowingABookOnTheShelf(t *testing.T) {
	l := New(borrowingDay, "The Hobbit")
	loan, err := l.Lend("ana", "The Hobbit")
	if err != nil {
		t.Fatal(err)
	}
	if n := l.OnLoan("ana"); n != 1 {
		t.Fatalf("books on loan: got %d, want 1", n)
	}
	want := borrowingDay().AddDate(0, 0, 21)
	if loan.Due.Format("2006-01-02") != want.Format("2006-01-02") {
		t.Fatalf("due: got %s, want %s", loan.Due.Format("2006-01-02"), want.Format("2006-01-02"))
	}
}

// borrowing-refused-at-the-limit
func TestBorrowingRefusedAtTheLimit(t *testing.T) {
	l := New(borrowingDay, "A", "B", "C", "D", "E", "F")
	for _, title := range []string{"A", "B", "C", "D", "E"} {
		if _, err := l.Lend("ana", title); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := l.Lend("ana", "F"); err != ErrAtLimit {
		t.Fatalf("got %v, want %v", err, ErrAtLimit)
	}
	if !l.OnShelf("F") {
		t.Fatal("the refused book left the shelf")
	}
}
