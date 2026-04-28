package utils

import (
	"encoding/json"
	"os"
)

const (
	StorageFile = "data.json"
)

type Message struct {
	Received  bool   `json:"received"`
	Timestamp int64  `json:"timestamp"`
	Text      string `json:"text"`
}

type Address struct {
	Address  string    `json:"address"`
	Messages []Message `json:"messages"`
}

type Data struct {
	Addresses []Address `json:"addresses"`
}

func LoadData() *Data {
	if _, err := os.Stat(StorageFile); os.IsNotExist(err) {
		return &Data{}
	}

	file, err := os.Open(StorageFile)
	if err != nil {
		Logf("utils error: error in opening data.json: %s", err.Error())
		return nil
	}
	defer file.Close()

	decoder := json.NewDecoder(file)

	var data Data
	err = decoder.Decode(&data)
	if err != nil {
		Logf("utils error: error in resolving data.json: %s", err.Error())
		return nil
	}

	return &data
}

func SaveData(data *Data) error {
	file, err := os.Create(StorageFile)
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")

	err = encoder.Encode(data)
	if err != nil {
		return err
	}

	return nil
}
