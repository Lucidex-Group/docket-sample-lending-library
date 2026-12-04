package library

import "testing"

var catalog = []Title{
	{Name: "The Hobbit", Author: "J. R. R. Tolkien", Subject: "Fantasy"},
	{Name: "Dune", Author: "Frank Herbert", Subject: "Science fiction"},
	{Name: "Dune Messiah", Author: "Frank Herbert", Subject: "Science fiction"},
}

// search-finds-a-title
func TestSearchFindsATitle(t *testing.T) {
	if got := Search(catalog, "hobbit"); len(got) != 1 || got[0].Name != "The Hobbit" {
		t.Fatalf("got %v", got)
	}
}

// search-finds-an-author
func TestSearchFindsAnAuthor(t *testing.T) {
	if got := Search(catalog, "Herbert"); len(got) != 2 {
		t.Fatalf("got %v, want both of Frank Herbert's", got)
	}
}
