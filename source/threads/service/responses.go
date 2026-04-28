package service

import (
	"encoding/json"
	"net"
)

type Response struct {
	Status int64 `json:"status"`
}

func responseSend(connection net.Conn, status int64) error {
	encoder := json.NewEncoder(connection)
	return encoder.Encode(Response{
		Status: status,
	})
}

func responseReceive(connection net.Conn) (int64, error) {
	var response Response
	decoder := json.NewDecoder(connection)
	err := decoder.Decode(&response)
	return response.Status, err
}
