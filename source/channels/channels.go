package channels

type ViewAddressChannels struct {
	AddAddress      chan ViewAddAddress
	RegisterAddress chan ViewRegisterAddress
}

type ViewMessageChannels struct {
	SendMessage    chan ViewSendMessage
	DeliverMessage chan ViewDeliverMessage
	ReceiveMessage chan ViewReceiveMessage
}

type ServiceMessageChannels struct {
	SendMessage    chan ServiceSendMassage
	DeliverMessage chan ServiceDeliverMessage
	ReceiveMessage chan ServiceReceiveMessage
}

func CreateViewAddressChannels() *ViewAddressChannels {
	return &ViewAddressChannels{
		AddAddress:      make(chan ViewAddAddress, 10),
		RegisterAddress: make(chan ViewRegisterAddress, 10),
	}
}

func CreateViewMessageChannels() *ViewMessageChannels {
	return &ViewMessageChannels{
		SendMessage:    make(chan ViewSendMessage, 10),
		DeliverMessage: make(chan ViewDeliverMessage, 10),
		ReceiveMessage: make(chan ViewReceiveMessage, 10),
	}
}

func CreateServiceMessageChannels() *ServiceMessageChannels {
	return &ServiceMessageChannels{
		SendMessage:    make(chan ServiceSendMassage, 10),
		DeliverMessage: make(chan ServiceDeliverMessage, 10),
		ReceiveMessage: make(chan ServiceReceiveMessage, 10),
	}
}
