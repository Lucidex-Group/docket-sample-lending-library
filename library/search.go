package library

import "strings"

// Title is a book in the catalog.
type Title struct {
	Name    string
	Author  string
	Subject string
}

// plain gives each accented letter the catalog holds as the letter without its accent, so that
// "Bronte" finds "Brontë" and "Garcia" finds "García". Letters with no plain form, such as "ß", are spelled out.
var plain = strings.NewReplacer(
	"à", "a", "á", "a", "â", "a", "ã", "a", "ä", "a", "å", "a", "ā", "a", "ă", "a", "ą", "a",
	"ç", "c", "ć", "c", "č", "c",
	"ď", "d", "đ", "d",
	"è", "e", "é", "e", "ê", "e", "ë", "e", "ē", "e", "ė", "e", "ę", "e", "ě", "e",
	"ì", "i", "í", "i", "î", "i", "ï", "i", "ī", "i", "į", "i", "ı", "i",
	"ł", "l", "ľ", "l", "ĺ", "l",
	"ñ", "n", "ń", "n", "ň", "n",
	"ò", "o", "ó", "o", "ô", "o", "õ", "o", "ö", "o", "ø", "o", "ō", "o", "ő", "o",
	"ŕ", "r", "ř", "r",
	"ś", "s", "š", "s", "ş", "s", "ß", "ss",
	"ť", "t", "ţ", "t",
	"ù", "u", "ú", "u", "û", "u", "ü", "u", "ū", "u", "ů", "u", "ű", "u", "ų", "u",
	"ý", "y", "ÿ", "y",
	"ź", "z", "ż", "z", "ž", "z",
	"æ", "ae", "œ", "oe",
)

// fold gives text in lower case with its accents taken off, as the catalog compares it.
func fold(text string) string {
	return plain.Replace(strings.ToLower(text))
}

// Search gives the titles whose name or author holds every word of the query, ignoring case and accents.
func Search(catalog []Title, query string) []Title {
	words := strings.Fields(fold(query))
	var found []Title
	for _, t := range catalog {
		text := fold(t.Name + " " + t.Author)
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
