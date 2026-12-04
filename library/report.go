package library

import "sort"

// Event is one loan or return at a branch.
type Event struct {
	Branch string
	Return bool
}

// DailyCount is one branch's loans and returns for a day.
type DailyCount struct {
	Branch         string
	Loans, Returns int
}

// DailyCirculation counts a day's loans and returns by branch, in branch order.
func DailyCirculation(events []Event) []DailyCount {
	by := map[string]*DailyCount{}
	for _, e := range events {
		c := by[e.Branch]
		if c == nil {
			c = &DailyCount{Branch: e.Branch}
			by[e.Branch] = c
		}
		if e.Return {
			c.Returns++
		} else {
			c.Loans++
		}
	}
	out := make([]DailyCount, 0, len(by))
	for _, c := range by {
		out = append(out, *c)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Branch < out[j].Branch })
	return out
}
