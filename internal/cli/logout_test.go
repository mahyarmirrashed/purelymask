package cli_test

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/mahyarmirrashed/purelymask/internal/cli"
)

func TestLogoutRemovesOnlyTheToken(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")

	err := cli.SaveConfig(path, exampleConfig())
	if err != nil {
		t.Fatalf("save: %v", err)
	}

	mustRunCommand(t, cli.Options{ConfigPath: path}, "logout")

	got, err := cli.LoadConfig(path)
	if err != nil {
		t.Fatalf("load: %v", err)
	}

	want := exampleConfig()
	want.Token = nil

	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestLogoutCreatesNoFileWhenNobodyIsLoggedIn(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")

	mustRunCommand(t, cli.Options{ConfigPath: path}, "logout")

	_, err := os.Stat(path)
	if !os.IsNotExist(err) {
		t.Errorf("stat error = %v, want a missing file", err)
	}
}
