package channels

type ViewAddAddress struct {
	Address string
}

type ViewRegisterAddress struct {
	Address string
}

type ViewSendMessage struct {
	Address string
	Text    string
}

type ViewDeliverMessage struct {
	Address   string
	Text      string
	Timestamp int64
}

type ViewReceiveMessage struct {
	Address   string
	Text      string
	Timestamp int64
}

type ServiceSendMassage struct {
	Address string
	Text    string
}

type ServiceDeliverMessage struct {
	Address string
	Text    string
}

type ServiceReceiveMessage struct {
	Address string
	Text    string
}
