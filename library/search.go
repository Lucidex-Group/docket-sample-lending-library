package library

import "strings"

// Title is a book in the catalog.
type Title struct {
	Name    string
	Author  string
	Subject string
}

// Search gives the titles whose name or author holds every word of the query, ignoring case.
func Search(catalog []Title, query string) []Title {
	words := strings.Fields(strings.ToLower(query))
	var found []Title
	for _, t := range catalog {
		text := strings.ToLower(t.Name + " " + t.Author)
		match := len(words) > 0
		for _, w := range words {
			if !strings.Contains(text, w) {
				match = false
				break
			}
		}
		if match {
			found = append(found, t)
		}
	}
	return found
}
