package cli

func logout(configPath string) error {
	config, err := LoadConfig(configPath)
	if err != nil {
		return err
	}

	if config.Token == nil {
		return nil
	}

	config.Token = nil

	return SaveConfig(configPath, config)
}
