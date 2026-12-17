package config

import "testing"

func TestLoadListenAddress(t *testing.T) {
	tests := []struct {
		name  string
		value string
		want  string
	}{
		{"default when unset", "", defaultListenAddress},
		{"from environment", "127.0.0.1:9000", "127.0.0.1:9000"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Setenv(listenAddressKey, test.value)

			got := Load().ListenAddress
			if got != test.want {
				t.Errorf("ListenAddress = %q, want %q", got, test.want)
			}
		})
	}
}
