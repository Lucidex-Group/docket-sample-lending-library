package library

import "testing"

var catalog = []Title{
	{Name: "The Hobbit", Author: "J. R. R. Tolkien", Subject: "Fantasy"},
	{Name: "Dune", Author: "Frank Herbert", Subject: "Science fiction"},
	{Name: "Dune Messiah", Author: "Frank Herbert", Subject: "Science fiction"},
	{Name: "Jane Eyre", Author: "Charlotte Brontë", Subject: "Classics"},
	{Name: "One Hundred Years of Solitude", Author: "Gabriel García Márquez", Subject: "Classics"},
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

// search-ignores-accents
func TestSearchIgnoresAccents(t *testing.T) {
	if got := Search(catalog, "Bronte"); len(got) != 1 || got[0].Name != "Jane Eyre" {
		t.Fatalf("got %v, want Jane Eyre", got)
	}
}

func TestSearchWithAccentsFindsThePlainSpelling(t *testing.T) {
	if got := Search(catalog, "Hérbert"); len(got) != 2 {
		t.Fatalf("got %v, want both of Frank Herbert's", got)
	}
}

func TestSearchIgnoresAccentsInEveryWord(t *testing.T) {
	if got := Search(catalog, "garcia marquez"); len(got) != 1 || got[0].Author != "Gabriel García Márquez" {
		t.Fatalf("got %v, want One Hundred Years of Solitude", got)
	}
}

func TestSearchWithNoWordsFindsNothing(t *testing.T) {
	if got := Search(catalog, "   "); len(got) != 0 {
		t.Fatalf("got %v, want nothing", got)
	}
}
