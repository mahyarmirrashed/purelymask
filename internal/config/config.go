package config

import "os"

const (
	defaultListenAddress = ":8080"
	listenAddressKey     = "PURELYMASK_LISTEN_ADDRESS"
)

type Config struct {
	ListenAddress string
}

func Load() Config {
	listenAddress := os.Getenv(listenAddressKey)
	if listenAddress == "" {
		listenAddress = defaultListenAddress
	}

	return Config{ListenAddress: listenAddress}
}
