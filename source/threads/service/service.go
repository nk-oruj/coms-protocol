package service

import (
	"encoding/json"
	"coms/source/channels"
	"coms/source/threads/control"
	"coms/source/utils"
	"net"
	"strings"
	"time"
)

type Service struct {
	address string
	port    string
	timeout time.Duration

	control         *control.Control
	messageChannels *channels.ServiceMessageChannels
}

func SetupService(
	control *control.Control,
	config *utils.Config,
	messageChannels *channels.ServiceMessageChannels) *Service {

	return &Service{
		address: config.Address,
		port:    config.Port,
		timeout: time.Duration(config.Timeout) * time.Second,

		control:         control,
		messageChannels: messageChannels,
	}
}

func (service *Service) handleSendMessage(address string, message string) {
	utils.Logf("service log: start of transmitting message payload")

	connection, err := net.DialTimeout("tcp", address+":"+service.port, service.timeout)
	if err != nil {
		utils.Logf("service warning: could not connect to receiver %s: %s", address, err.Error())
		return
	}
	defer connection.Close()

	messageJSON, err := json.Marshal(message)
	if err != nil {
		utils.Logf("service error: could not build json for message payload: %s", err.Error())
		return
	}

	err = payloadSend(connection, Payload{
		Type: "MESSAGE",
		Data: messageJSON,
	})
	if err != nil {
		utils.Logf("service warning: could not send message pyload to receiver \"%s\": %s", address, err.Error())
		return
	}

	response, err := responseReceive(connection)
	if err != nil {
		utils.Logf("service warning: could not resolve message response \"%s\": %s", address, err.Error())
		return
	}

	if response != 0 {
		utils.Logf("service log: receiver declined message payload \"%s\"", address)
		return
	}

	service.messageChannels.DeliverMessage <- channels.ServiceDeliverMessage{
		Address: address,
		Text:    message,
	}

	utils.Logf("service log: end of transmitting message payload")
}

func (service *Service) handleReceiveMessage(connection net.Conn, payload Payload) {
	utils.Logf("service log: start of receiving message payload")

	transmitter, _, err := net.SplitHostPort(connection.RemoteAddr().String())
	if err != nil {
		utils.Logf("service warning: could not resolve message payload transmitter \"%s\": %s", connection.RemoteAddr().String(), err.Error())
		return
	}

	if strings.Contains(transmitter, ":") {
		transmitter = "[" + transmitter + "]"
	}

	if !service.control.HasAddress(transmitter) {
		utils.Logf("service log: unregistered message transmitter \"%s\"", transmitter)
		responseSend(connection, 1)
		return
	}

	var message string
	payloadProcess(payload, &message)

	service.messageChannels.ReceiveMessage <- channels.ServiceReceiveMessage{
		Address: transmitter,
		Text:    message,
	}

	err = responseSend(connection, 0)
	if err != nil {
		utils.Logf("service log: could not send message response to transmitter \"%s\": %s", transmitter, err.Error())
		return
	}

	utils.Logf("service log: end of receiving message payload")
}

func (service *Service) handleConnection(connection net.Conn) {
	defer connection.Close()

	payload, err := payloadReceive(connection)
	if err != nil {
		utils.Logf("service warning: could not receive payload from transmitter \"%s\": %s", connection.RemoteAddr().String(), err.Error())
		return
	}

	switch payload.Type {
	case "MESSAGE":
		service.handleReceiveMessage(connection, payload)
	}
}

func (service *Service) Run(quit chan struct{}) {
	fullAddress := service.address + ":" + service.port

	listener, err := net.Listen("tcp", fullAddress)
	if err != nil {
		utils.Logf("service panic: could not run service on \"%s\": %s", fullAddress, err.Error())
		quit <- struct{}{}
		return
	}
	defer listener.Close()

	for {
		select {
		case data := <-service.messageChannels.SendMessage:
			go service.handleSendMessage(data.Address, data.Text)

		default:
			listener.(*net.TCPListener).SetDeadline(time.Now().Add(time.Second))

			conn, err := listener.Accept()
			if err != nil {
				if ne, ok := err.(net.Error); ok && ne.Timeout() {
					continue
				}

				utils.Logf("service warning: %s", err.Error())
				continue
			}

			go service.handleConnection(conn)
		}
	}
}
