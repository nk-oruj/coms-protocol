package control

import (
	"coms/source/channels"
	"coms/source/utils"
)

type Control struct {
	data                   *utils.Data
	viewAddressChannels    *channels.ViewAddressChannels
	viewMessageChannels    *channels.ViewMessageChannels
	serviceMessageChannels *channels.ServiceMessageChannels
}

func SetupControl(
	data *utils.Data,
	viewAddressChannels *channels.ViewAddressChannels,
	viewMessageChannels *channels.ViewMessageChannels,
	serviceMessageChannels *channels.ServiceMessageChannels) *Control {

	return &Control{
		data:                   data,
		viewAddressChannels:    viewAddressChannels,
		viewMessageChannels:    viewMessageChannels,
		serviceMessageChannels: serviceMessageChannels,
	}
}

func (control *Control) Run() {
	for {
		select {
		case data := <-control.viewAddressChannels.AddAddress:
			go control.handleViewAddAddress(data)
			continue

		case data := <-control.viewMessageChannels.SendMessage:
			go control.handleViewSendMessage(data)
			continue

		case data := <-control.serviceMessageChannels.DeliverMessage:
			go control.handleServiceDeliverMessage(data)
			continue

		case data := <-control.serviceMessageChannels.ReceiveMessage:
			go control.handleServiceReceiveMessage(data)
			continue
		}
	}
}
