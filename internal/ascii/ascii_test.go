package ascii_test

import (
	"testing"

	"github.com/mahyarmirrashed/purelymask/internal/ascii"
)

func TestIsPrintable(t *testing.T) {
	tests := []struct {
		name string
		text string
		want bool
	}{
		{"empty", "", true},
		{"letters and digits", "alice42", true},
		{"space, the first printable character", " ", true},
		{"tilde, the last printable character", "~", true},
		{"symbols", "a'b\"c\\d;e", true},
		{"newline", "ali\nce", false},
		{"tab", "ali\tce", false},
		{"NUL byte", "ali\x00ce", false},
		{"unit separator, just below the space", "\x1f", false},
		{"delete, just above the tilde", "\x7f", false},
		{"non-ASCII letter", "alicé", false},
		{"emoji", "alice🙂", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ascii.IsPrintable(tt.text)
			if got != tt.want {
				t.Errorf("IsPrintable(%q) = %v, want %v", tt.text, got, tt.want)
			}
		})
	}
}
