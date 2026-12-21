package ascii

import "strings"

func IsPrintable(text string) bool {
	return !strings.ContainsFunc(text, func(character rune) bool {
		return character < ' ' || character > '~'
	})
}
