package control

import (
	"coms/source/channels"
	"coms/source/utils"
	"time"
)

func (control *Control) handleViewAddAddress(data channels.ViewAddAddress) {
	if !control.HasAddress(data.Address) {
		control.data.Addresses = append(control.data.Addresses, utils.Address{
			Address:  data.Address,
			Messages: []utils.Message{},
		})

		control.viewAddressChannels.RegisterAddress <- channels.ViewRegisterAddress{
			Address: data.Address,
		}
	}

	err := utils.SaveData(control.data)
	if err != nil {
		utils.Logf("control error: handleViewAddAddress failed saving data: %s", err.Error())
	}
}

func (control *Control) handleViewSendMessage(data channels.ViewSendMessage) {
	control.serviceMessageChannels.SendMessage <- channels.ServiceSendMassage{
		Address: data.Address,
		Text:    data.Text,
	}
}

func (control *Control) handleServiceDeliverMessage(data channels.ServiceDeliverMessage) {
	for i := range control.data.Addresses {
		if control.data.Addresses[i].Address == data.Address {
			messageData := utils.Message{
				Received:  false,
				Timestamp: time.Now().UnixNano(),
				Text:      data.Text,
			}

			control.data.Addresses[i].Messages = append(control.data.Addresses[i].Messages, messageData)

			control.viewMessageChannels.DeliverMessage <- channels.ViewDeliverMessage{
				Address:   data.Address,
				Text:      data.Text,
				Timestamp: messageData.Timestamp,
			}
		}
	}

	err := utils.SaveData(control.data)
	if err != nil {
		utils.Logf("control error: handleServiceDeliverMessage failed saving data: %s", err.Error())
	}
}

func (control *Control) handleServiceReceiveMessage(data channels.ServiceReceiveMessage) {
	for i := range control.data.Addresses {
		if control.data.Addresses[i].Address == data.Address {
			messageData := utils.Message{
				Received:  true,
				Timestamp: time.Now().UnixNano(),
				Text:      data.Text,
			}

			control.data.Addresses[i].Messages = append(control.data.Addresses[i].Messages, messageData)

			control.viewMessageChannels.ReceiveMessage <- channels.ViewReceiveMessage{
				Address:   data.Address,
				Text:      data.Text,
				Timestamp: messageData.Timestamp,
			}
		}
	}

	err := utils.SaveData(control.data)
	if err != nil {
		utils.Logf("control error: handleServiceReceiveMessage failed saving data: %s", err.Error())
	}
}
