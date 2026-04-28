package utils

import (
	"encoding/json"
	"os"

	"github.com/go-playground/validator"
)

const (
	configFilename = "config.json"
)

type Config struct {
	Address string `json:"address" validate:"required"`
	Port    string `json:"port" validate:"required"`
	Timeout int    `json:"connection_timeout" validate:"required"`
}

func LoadConfig() *Config {
	if _, err := os.Stat(configFilename); os.IsNotExist(err) {
		configDefault := &Config{
			Address: "[::]",
			Port:    "31513",
			Timeout: 5,
		}

		file, err := os.Create(configFilename)
		if err != nil {
			Logf("utils error: error in creating config.json: %s", err.Error())
			return nil
		}
		defer file.Close()

		encoder := json.NewEncoder(file)
		encoder.SetIndent("", "  ")

		err = encoder.Encode(configDefault)
		if err != nil {
			Logf("utils error: error in writing config.json: %s", err.Error())
			return nil
		}

		return configDefault
	}

	content, err := os.ReadFile("config.json")
	if err != nil {
		Logf("utils error: error reading config.json: %s", err.Error())
		return nil
	}

	var config Config
	if err := json.Unmarshal(content, &config); err != nil {
		Logf("utils error: error parsing json to config: %s", err.Error())
		return nil
	}

	validator := validator.New()
	err = validator.Struct(config)
	if err != nil {
		Logf("utils error: error validating config.json: %s", err.Error())
		return nil
	}

	return &config
}
