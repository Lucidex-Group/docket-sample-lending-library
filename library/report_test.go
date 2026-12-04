package library

import "testing"

// reports-daily-loans-and-returns-by-branch
func TestDailyLoansAndReturnsByBranch(t *testing.T) {
	got := DailyCirculation([]Event{{Branch: "Eastside"}, {Branch: "Central"}, {Branch: "Central", Return: true}, {Branch: "Central"}})
	want := []DailyCount{{Branch: "Central", Loans: 2, Returns: 1}, {Branch: "Eastside", Loans: 1}}
	if len(got) != 2 || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}
