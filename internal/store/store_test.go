package store_test

import (
	"database/sql"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mahyarmirrashed/purelymask/internal/store"
)

const (
	exampleDatabaseName  = "purelymask.db"
	exampleDestination   = "me@example.org"
	exampleDomain        = "example.com"
	exampleIssuer        = "https://id.example.com"
	exampleLocalPart     = "abc"
	exampleName          = "alice"
	exampleNote          = "work account"
	exampleRoutingRuleID = 42
	exampleUsername      = "alice.smith"
	privateFileMode      = os.FileMode(0o600)
)

func TestOpen(t *testing.T) {
	path := testDatabasePath(t)

	openTestStore(t, path)

	got := fileMode(t, path)
	if got != privateFileMode {
		t.Errorf("mode = %v, want %v", got, privateFileMode)
	}
}

func TestOpenAcceptsExistingEmptyFile(t *testing.T) {
	path := testDatabasePath(t)

	err := os.WriteFile(path, nil, privateFileMode)
	if err != nil {
		t.Fatalf("write file: %v", err)
	}

	openTestStore(t, path)
}

func TestOpenKeepsExistingDatabaseData(t *testing.T) {
	path := testDatabasePath(t)

	first := openTestStore(t, path)
	migrateTestStore(t, first)

	created := createTestUser(t, first, exampleName)

	err := first.Close()
	if err != nil {
		t.Fatalf("close: %v", err)
	}

	second := openTestStore(t, path)

	got, err := second.FindUserByIdentity(t.Context(), created.Issuer, created.Subject)
	if err != nil {
		t.Fatalf("find user by identity: %v", err)
	}

	if got != created {
		t.Errorf("got %+v, want %+v", got, created)
	}
}

func TestOpenSetsExistingFileMode(t *testing.T) {
	const existingMode = 0o644

	path := testDatabasePath(t)

	err := os.WriteFile(path, nil, existingMode)
	if err != nil {
		t.Fatalf("write file: %v", err)
	}

	// The umask may have cleared some bits
	err = os.Chmod(path, existingMode)
	if err != nil {
		t.Fatalf("chmod: %v", err)
	}

	openTestStore(t, path)

	got := fileMode(t, path)
	if got != privateFileMode {
		t.Errorf("mode = %v, want %v", got, privateFileMode)
	}
}

func TestOpenRejectsEmptyPath(t *testing.T) {
	_, err := store.Open(t.Context(), "")
	if err == nil {
		t.Error("want an error, got nil")
	}
}

func TestOpenRejectsFileThatIsNotADatabase(t *testing.T) {
	path := testDatabasePath(t)

	err := os.WriteFile(path, []byte(strings.Repeat("not a database ", 10)), privateFileMode)
	if err != nil {
		t.Fatalf("write file: %v", err)
	}

	_, err = store.Open(t.Context(), path)
	if err == nil {
		t.Error("want an error, got nil")
	}
}

func TestOpenRejectsMissingDirectory(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing", exampleDatabaseName)

	_, err := store.Open(t.Context(), path)
	if !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("error = %v, want ErrNotExist", err)
	}
}

func TestOpenRejectsDirectory(t *testing.T) {
	_, err := store.Open(t.Context(), t.TempDir())
	if err == nil {
		t.Error("want an error, got nil")
	}
}

func TestMigrate(t *testing.T) {
	testStore := openTestStore(t, testDatabasePath(t))

	migrateTestStore(t, testStore)

	owner := createTestUser(t, testStore, exampleName)
	createTestApprovedDomain(t, testStore, exampleDomain)
	createTestAlias(t, testStore, owner.ID, exampleDomain, exampleLocalPart, "")
}

func TestMigrateAgainKeepsData(t *testing.T) {
	testStore := newTestStore(t)
	created := createTestUser(t, testStore, exampleName)

	migrateTestStore(t, testStore)

	got, err := testStore.FindUserByIdentity(t.Context(), created.Issuer, created.Subject)
	if err != nil {
		t.Fatalf("find user by identity: %v", err)
	}

	if got != created {
		t.Errorf("got %+v, want %+v", got, created)
	}
}

func TestMigrateKeepsExistingDatabaseData(t *testing.T) {
	path := testDatabasePath(t)

	first := openTestStore(t, path)
	migrateTestStore(t, first)

	created := createTestUser(t, first, exampleName)

	err := first.Close()
	if err != nil {
		t.Fatalf("close: %v", err)
	}

	second := openTestStore(t, path)
	migrateTestStore(t, second)

	got, err := second.FindUserByIdentity(t.Context(), created.Issuer, created.Subject)
	if err != nil {
		t.Fatalf("find user by identity: %v", err)
	}

	if got != created {
		t.Errorf("got %+v, want %+v", got, created)
	}
}

func TestMigrateRejectsExistingTables(t *testing.T) {
	path := testDatabasePath(t)

	createExistingUsersTable(t, path)

	testStore := openTestStore(t, path)

	err := testStore.Migrate(t.Context())
	if err == nil {
		t.Error("want an error, got nil")
	}
}

func createExistingUsersTable(t *testing.T, path string) {
	t.Helper()

	db, err := sql.Open("sqlite", "file:"+path)
	if err != nil {
		t.Fatalf("open %s: %v", path, err)
	}

	_, err = db.ExecContext(t.Context(), "CREATE TABLE users (id INTEGER PRIMARY KEY)")
	if err != nil {
		t.Fatalf("create users table: %v", err)
	}

	err = db.Close()
	if err != nil {
		t.Fatalf("close %s: %v", path, err)
	}
}

func fileMode(t *testing.T, path string) os.FileMode {
	t.Helper()

	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat %s: %v", path, err)
	}

	return info.Mode().Perm()
}

func migrateTestStore(t *testing.T, testStore *store.Store) {
	t.Helper()

	err := testStore.Migrate(t.Context())
	if err != nil {
		t.Fatalf("migrate store: %v", err)
	}
}

func newTestStore(t *testing.T) *store.Store {
	t.Helper()

	testStore := openTestStore(t, testDatabasePath(t))
	migrateTestStore(t, testStore)

	return testStore
}

func openTestStore(t *testing.T, path string) *store.Store {
	t.Helper()

	testStore, err := store.Open(t.Context(), path)
	if err != nil {
		t.Fatalf("open store %s: %v", path, err)
	}
	t.Cleanup(func() { _ = testStore.Close() })

	return testStore
}

func testDatabasePath(t *testing.T) string {
	t.Helper()

	return filepath.Join(t.TempDir(), exampleDatabaseName)
}
