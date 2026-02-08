package config

import (
	"encoding/json"
	"fmt"
	"os"
)

const fileName string = ".gatorconfig.json"

type Config struct {
	DbURL       string `json:"db_url"`
	CurrentName string `json:"current_user_name"`
}

func (c *Config) SetUser(currentName string) error {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		fmt.Println("Something wrong finding the home directory.")
		return err
	}
	path := homeDir + "/" + fileName
	c.CurrentName = currentName
	data, err := json.Marshal(c)
	if err != nil {
		fmt.Println("Marshal went bad")
		return err
	}
	if err := os.WriteFile(path, data, 0600); err != nil {
		fmt.Println("something wrong writing config file")
		return err
	}
	return nil
}

func Read() (Config, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		fmt.Println("Something wrong finding the home directory.")
		return Config{}, err
	}
	path := homeDir + "/" + fileName
	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Println("Something wrong reading json file.")
		return Config{}, err
	}
	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		fmt.Println("Something wrong unmarshalling.")
		return Config{}, err
	}

	return cfg, nil
}
