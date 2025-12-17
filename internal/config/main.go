package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path"
)

const fileName = ".gatorconfig.json"

type Config struct {
	DBUrl           string `json:"db_url"`
	CurrentUsername string `json:"current_user_name"`
}

func getConfigFilePath() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("error reading user home directory %w", err)
	}
	return path.Join(homeDir, fileName), nil
}

func (c *Config) SetUser(username string) error {
	c.CurrentUsername = username
	data, err := json.Marshal(c)
	if err != nil {
		return fmt.Errorf("error marshal data %w", err)
	}

	filePath, err := getConfigFilePath()
	if err != nil {
		return fmt.Errorf("error retrieving file path %w", err)
	}

	err = os.WriteFile(filePath, data, os.FileMode(os.O_WRONLY))
	if err != nil {
		return fmt.Errorf("error writing to file %w", err)
	}

	return nil
}

func Read() (Config, error) {
	filePath, err := getConfigFilePath()
	if err != nil {
		return Config{}, fmt.Errorf("error retrieving file path %w", err)
	}
	data, err := os.ReadFile(filePath)
	if err != nil {
		return Config{}, fmt.Errorf("error reading file %w", err)
	}
	var config Config
	if err = json.Unmarshal(data, &config); err != nil {
		return Config{}, fmt.Errorf("error unmarshal data %w", err)
	}

	return config, nil
}
