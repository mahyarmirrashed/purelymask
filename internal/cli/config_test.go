package cli_test

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"golang.org/x/oauth2"

	"github.com/mahyarmirrashed/purelymask/internal/cli"
)

const privateFileMode = 0o600

func TestLoadConfigReturnsAnEmptyConfigWhenTheFileIsMissing(t *testing.T) {
	got, err := cli.LoadConfig(filepath.Join(t.TempDir(), "config.json"))
	if err != nil {
		t.Fatalf("load: %v", err)
	}

	if !reflect.DeepEqual(got, cli.Config{}) {
		t.Errorf("got %+v, want an empty config", got)
	}
}

func TestLoadConfigRejectsInvalidJSON(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	writeTestFile(t, path, "not json")

	_, err := cli.LoadConfig(path)
	if err == nil {
		t.Error("want an error, got nil")
	}
}

func TestSaveThenLoadConfigReturnsTheSameConfig(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	want := exampleConfig()

	err := cli.SaveConfig(path, want)
	if err != nil {
		t.Fatalf("save: %v", err)
	}

	got, err := cli.LoadConfig(path)
	if err != nil {
		t.Fatalf("load: %v", err)
	}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestSaveConfigCreatesMissingDirectories(t *testing.T) {
	path := filepath.Join(t.TempDir(), "purelymask", "config.json")

	err := cli.SaveConfig(path, exampleConfig())
	if err != nil {
		t.Fatalf("save: %v", err)
	}

	if _, err := os.Stat(path); err != nil {
		t.Errorf("stat: %v", err)
	}
}

func TestSaveConfigCreatesTheFileWithPrivateMode(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")

	err := cli.SaveConfig(path, exampleConfig())
	if err != nil {
		t.Fatalf("save: %v", err)
	}

	assertFileMode(t, path, privateFileMode)
}

func TestSaveConfigMakesAnExistingFilePrivate(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	writeTestFile(t, path, "{}")

	err := os.Chmod(path, 0o644)
	if err != nil {
		t.Fatalf("chmod: %v", err)
	}

	err = cli.SaveConfig(path, exampleConfig())
	if err != nil {
		t.Fatalf("save: %v", err)
	}

	assertFileMode(t, path, privateFileMode)
}

func TestSaveConfigLeavesNoTemporaryFile(t *testing.T) {
	directory := t.TempDir()

	err := cli.SaveConfig(filepath.Join(directory, "config.json"), exampleConfig())
	if err != nil {
		t.Fatalf("save: %v", err)
	}

	entries, err := os.ReadDir(directory)
	if err != nil {
		t.Fatalf("read directory: %v", err)
	}

	if len(entries) != 1 {
		t.Errorf("directory has %d files, want 1", len(entries))
	}
}

func assertFileMode(t *testing.T, path string, want os.FileMode) {
	t.Helper()

	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat: %v", err)
	}

	if got := info.Mode().Perm(); got != want {
		t.Errorf("mode = %o, want %o", got, want)
	}
}

func exampleConfig() cli.Config {
	return cli.Config{
		Server:   "https://purelymask.example.com",
		Issuer:   "https://id.example.com",
		ClientID: "example-client-id",
		Audience: "https://purelymask.example.com",
		Token: &oauth2.Token{
			AccessToken:  "example-access-token",
			TokenType:    "Bearer",
			RefreshToken: "example-refresh-token",
			Expiry:       time.Date(2000, 1, 1, 1, 0, 0, 0, time.UTC),
		},
	}
}

func writeTestFile(t *testing.T, path, content string) {
	t.Helper()

	err := os.WriteFile(path, []byte(content), privateFileMode)
	if err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}
