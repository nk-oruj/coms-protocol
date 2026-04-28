package service

import (
	"encoding/json"
	"net"
)

type Payload struct {
	Type string          `json:"type"`
	Data json.RawMessage `json:"data"`
}

func payloadSend(connection net.Conn, payload Payload) error {
	encoder := json.NewEncoder(connection)
	return encoder.Encode(payload)
}

func payloadReceive(connection net.Conn) (Payload, error) {
	var payload Payload
	decoder := json.NewDecoder(connection)
	err := decoder.Decode(&payload)
	return payload, err
}

func payloadProcess(payload Payload, value any) {
	data, _ := json.Marshal(payload.Data)
	json.Unmarshal(data, value)
}
