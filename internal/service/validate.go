package service

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/mahyarmirrashed/purelymask/internal/store"
)

func checkIsAddress(destination string) error {
	localPart, domain, found := strings.Cut(destination, "@")
	hasOneAt := found && !strings.Contains(domain, "@")
	hasWhitespace := strings.ContainsFunc(destination, unicode.IsSpace)

	if !hasOneAt || localPart == "" || domain == "" || hasWhitespace {
		return fmt.Errorf("destination is not an address: %w", ErrInvalid)
	}

	return nil
}

func checkIsAdmin(user store.User) error {
	if isAdmin(user) {
		return nil
	}

	return ErrForbidden
}

func isAdmin(user store.User) bool {
	return user.Role == store.RoleAdmin
}

func isOwner(user store.User, alias store.Alias) bool {
	return alias.OwnerID == user.ID
}
