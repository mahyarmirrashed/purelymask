package service

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"strings"

	"golang.org/x/net/publicsuffix"
)

// RNG returns a random number from [0,upperBound)
type RNG func(upperBound int) int

type Mode string

const (
	ModeRandom Mode = "random"
	ModeSite   Mode = "site"
	ModeWords  Mode = "words"
)

const (
	// lowercase letters and digits only: symbolic subaddressing drops everything after + _ - .
	alphabet = "abcdefghijklmnopqrstuvwxyz0123456789"

	randomLength      = 8
	siteLabelLength   = 10
	siteSuffixLength  = 4
	wordsSuffixLength = 2
)

var adjectives = []string{
	"able", "agile", "amber", "ample", "ancient", "arctic", "bold", "bouncy",
	"brave", "breezy", "bright", "brisk", "calm", "candid", "careful", "cheery",
	"clever", "cosmic", "cozy", "crisp", "curious", "dapper", "daring", "deft",
	"dusty", "eager", "early", "earnest", "electric", "famous", "fancy",
	"fearless", "fiery", "fluffy", "fond", "frosty", "gentle", "giant", "glad",
	"gleeful", "golden", "grand", "happy", "hardy", "hasty", "hearty", "honest",
	"humble", "icy", "jaunty", "jolly", "keen", "kind", "lively", "lucky",
	"lunar", "mellow", "merry", "mighty", "misty", "modest", "nimble", "noble",
	"odd", "patient", "peppy", "plucky", "polite", "proud", "quick", "quiet",
	"rapid", "rare", "robust", "rustic", "shiny", "silent", "silver", "sleepy",
	"smooth", "snowy", "solar", "speedy", "spry", "steady", "sturdy", "sunny",
	"swift", "tender", "tidy", "tiny", "upbeat", "vivid", "warm", "wild", "wise",
	"witty", "zany", "zesty",
}

var nouns = []string{
	"badger", "bat", "beaver", "bee", "beetle", "bison", "bobcat", "camel",
	"condor", "coyote", "crane", "cricket", "crow", "deer", "dingo", "dolphin",
	"dove", "eagle", "falcon", "ferret", "finch", "fox", "frog", "gazelle",
	"gecko", "goat", "goose", "hare", "hawk", "heron", "horse", "ibis", "iguana",
	"jackal", "jaguar", "kiwi", "koala", "lark", "lemur", "leopard", "lion",
	"lizard", "llama", "lynx", "magpie", "mantis", "marmot", "mink", "moose",
	"moth", "newt", "ocelot", "orca", "osprey", "otter", "owl", "panda", "parrot",
	"pelican", "penguin", "pigeon", "puffin", "puma", "quail", "rabbit",
	"raccoon", "raven", "robin", "salmon", "seal", "shark", "shrew", "sparrow",
	"squid", "stoat", "stork", "swan", "tapir", "tiger", "toad", "trout",
	"turtle", "vole", "walrus", "weasel", "whale", "wolf", "wombat", "yak",
	"zebra",
}

func CryptoRNG(upperBound int) int {
	number, err := rand.Int(rand.Reader, big.NewInt(int64(upperBound)))
	if err != nil {
		panic(err) // rand.Reader never fails, see go doc crypto/rand.Read
	}

	return int(number.Int64())
}

func randomLettersAndDigits(rng RNG, length int) string {
	var text strings.Builder

	for range length {
		text.WriteByte(alphabet[rng(len(alphabet))])
	}

	return text.String()
}

// like x7k2q9m4
func randomLocalPart(rng RNG) string {
	return randomLettersAndDigits(rng, randomLength)
}

// like googlex7k2
func siteLocalPart(rng RNG, site string) (string, error) {
	// Keep only the name, like google from mail.google.com
	hostname := strings.ToLower(site)

	registrableDomain, err := publicsuffix.EffectiveTLDPlusOne(hostname)
	if err != nil {
		registrableDomain = hostname // localhost, an ip address or a bare suffix has none
	}

	firstLabel, _, _ := strings.Cut(registrableDomain, ".")

	var label strings.Builder

	for i := 0; i < len(firstLabel) && label.Len() < siteLabelLength; i++ {
		character := firstLabel[i]
		isLetterOrDigit := character >= 'a' && character <= 'z' || character >= '0' && character <= '9'

		if isLetterOrDigit {
			label.WriteByte(character)
		}
	}

	if label.Len() == 0 {
		return "", fmt.Errorf("site has no letters or digits: %w", ErrInvalid)
	}

	suffix := randomLettersAndDigits(rng, siteSuffixLength)

	return label.String() + suffix, nil
}

// like quietotter4k
func wordsLocalPart(rng RNG) string {
	adjective := adjectives[rng(len(adjectives))]
	noun := nouns[rng(len(nouns))]
	suffix := randomLettersAndDigits(rng, wordsSuffixLength)

	return adjective + noun + suffix
}

func (s *Service) newLocalPart(mode Mode, site string) (string, error) {
	switch mode {
	case ModeRandom, "":
		return randomLocalPart(s.rng), nil
	case ModeSite:
		return siteLocalPart(s.rng, site)
	case ModeWords:
		return wordsLocalPart(s.rng), nil
	default:
		return "", fmt.Errorf("unknown mode %q: %w", mode, ErrInvalid)
	}
}
