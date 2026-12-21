package service_test

import (
	"errors"
	"regexp"
	"strings"
	"testing"

	"github.com/mahyarmirrashed/purelymask/internal/service"
)

const (
	// an email local part is at most 64 characters (RFC 5321)
	maxLocalPartLength = 64

	// pinned here, not read from the source, so changing the source fails the test
	allowedCharacters = "abcdefghijklmnopqrstuvwxyz0123456789"
	randomNameLength  = 8
	siteSuffixLength  = 4
)

var lettersAndDigits = regexp.MustCompile("^[" + allowedCharacters + "]+$")

func TestCryptoRNGReturnsEveryNumberBelowTheUpperBoundAndNothingElse(t *testing.T) {
	const upperBound = 3

	// 100 draws miss a number with a chance of about 7 in 10^18
	const draws = 100

	seen := make(map[int]bool)

	for range draws {
		number := service.CryptoRNG(upperBound)
		if number < 0 || number >= upperBound {
			t.Fatalf("number = %d, want one in [0, %d)", number, upperBound)
		}

		seen[number] = true
	}

	if len(seen) != upperBound {
		t.Errorf("saw %d different numbers, want %d", len(seen), upperBound)
	}
}

func TestCreateAliasWithRandomMode(t *testing.T) {
	env := newTestEnv(t)

	created, err := env.service.CreateAlias(t.Context(), env.alice, service.CreateParams{Mode: service.ModeRandom})
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	if !lettersAndDigits.MatchString(created.LocalPart) || len(created.LocalPart) != randomNameLength {
		t.Errorf("local part = %q, want %d letters and digits", created.LocalPart, randomNameLength)
	}
}

func TestCreateAliasWithNoModeUsesRandomMode(t *testing.T) {
	env := newTestEnv(t)

	created, err := env.service.CreateAlias(t.Context(), env.alice, service.CreateParams{})
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	if !lettersAndDigits.MatchString(created.LocalPart) || len(created.LocalPart) != randomNameLength {
		t.Errorf("local part = %q, want %d letters and digits", created.LocalPart, randomNameLength)
	}
}

func TestCreateAliasWithRandomModeUsesEveryLetterAndDigitAndNothingElse(t *testing.T) {
	namesToReachEveryCharacter := len(allowedCharacters)/randomNameLength + 1

	env := newTestEnv(t)
	counting := env.newService(countingRNG())

	seen := make(map[rune]bool)

	for range namesToReachEveryCharacter {
		created, err := counting.CreateAlias(t.Context(), env.alice, service.CreateParams{Domain: exampleDomain})
		if err != nil {
			t.Fatalf("create: %v", err)
		}

		for _, character := range created.LocalPart {
			if !strings.ContainsRune(allowedCharacters, character) {
				t.Errorf("unexpected character %q in %q", character, created.LocalPart)
			}

			seen[character] = true
		}
	}

	for _, character := range allowedCharacters {
		if !seen[character] {
			t.Errorf("character %q never appeared in %d names", character, namesToReachEveryCharacter)
		}
	}
}

func TestCreateAliasWithWordsMode(t *testing.T) {
	env := newTestEnv(t)

	created, err := env.service.CreateAlias(t.Context(), env.alice, service.CreateParams{Mode: service.ModeWords})
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	if !lettersAndDigits.MatchString(created.LocalPart) || len(created.LocalPart) > maxLocalPartLength {
		t.Errorf("local part = %q, want at most %d letters and digits", created.LocalPart, maxLocalPartLength)
	}
}

func TestCreateAliasWithWordsModeIsTwoWordsAndASuffix(t *testing.T) {
	env := newTestEnv(t)
	lastNumber := env.newService(func(n int) int { return n - 1 })

	created, err := lastNumber.CreateAlias(t.Context(), env.alice, service.CreateParams{Mode: service.ModeWords})
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	// the last character of the alphabet is 9, so the suffix is 99, and two words are more than 5 letters
	want := regexp.MustCompile(`^[a-z]{6,}99$`)
	if !want.MatchString(created.LocalPart) {
		t.Errorf("local part = %q, want words and the suffix 99", created.LocalPart)
	}
}

func TestCreateAliasWithSiteMode(t *testing.T) {
	tests := []struct {
		site       string
		wantPrefix string
	}{
		{"github.com", "github"},
		{"www.github.com", "github"},
		{"GitHub.com", "github"},
		{"git-hub.com", "github"},
		{"averyverylongname.example", "averyveryl"},
		{"mail.google.com", "google"},
		{"m.facebook.com", "facebook"},
		{"www.bbc.co.uk", "bbc"},
		{"foo.blogspot.com", "foo"},
		{"localhost", "localhost"},
		{"192.168.1.1", "192"},
		{"co.uk", "co"},
		{"123.example", "123"},
	}

	for _, tt := range tests {
		t.Run(tt.site, func(t *testing.T) {
			env := newTestEnv(t)

			params := service.CreateParams{Mode: service.ModeSite, Site: tt.site}

			created, err := env.service.CreateAlias(t.Context(), env.alice, params)
			if err != nil {
				t.Fatalf("create: %v", err)
			}

			wantLength := len(tt.wantPrefix) + siteSuffixLength

			isLettersAndDigits := lettersAndDigits.MatchString(created.LocalPart)
			hasWantLength := len(created.LocalPart) == wantLength
			hasWantPrefix := strings.HasPrefix(created.LocalPart, tt.wantPrefix)

			if !isLettersAndDigits || !hasWantLength || !hasWantPrefix {
				t.Errorf("local part = %q, want %q and %d letters and digits", created.LocalPart, tt.wantPrefix, siteSuffixLength)
			}
		})
	}
}

func TestCreateAliasWithSiteModeRejectsEmptySite(t *testing.T) {
	assertSiteModeRejectsSite(t, "")
}

func TestCreateAliasWithSiteModeRejectsSiteOfOnlyASymbol(t *testing.T) {
	assertSiteModeRejectsSite(t, "-.-")
}

func TestCreateAliasWithSiteModeRejectsSiteOfOnlyDots(t *testing.T) {
	assertSiteModeRejectsSite(t, "...")
}

func TestCreateAliasRejectsUnknownMode(t *testing.T) {
	env := newTestEnv(t)

	_, err := env.service.CreateAlias(t.Context(), env.alice, service.CreateParams{Mode: "emoji"})
	if !errors.Is(err, service.ErrInvalid) {
		t.Errorf("error = %v, want %v", err, service.ErrInvalid)
	}

	assertNoAliasesOrRules(t, env)
}

func assertSiteModeRejectsSite(t *testing.T, site string) {
	t.Helper()

	env := newTestEnv(t)

	_, err := env.service.CreateAlias(t.Context(), env.alice, service.CreateParams{Mode: service.ModeSite, Site: site})
	if !errors.Is(err, service.ErrInvalid) {
		t.Errorf("error = %v, want %v", err, service.ErrInvalid)
	}

	assertNoAliasesOrRules(t, env)
}

func countingRNG() service.RNG {
	next := 0

	return func(upperBound int) int {
		value := next % upperBound
		next++

		return value
	}
}
