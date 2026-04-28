package view

import (
	"coms/source/channels"
	"coms/source/utils"
	"time"

	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"
)

func (view View) waitForEvent() tea.Cmd {
	return func() tea.Msg {
		select {
		case data := <-view.addressChannels.RegisterAddress:
			return data
		case data := <-view.messageChannels.DeliverMessage:
			return data
		case data := <-view.messageChannels.ReceiveMessage:
			return data
		}
	}
}

func messageToItem(received bool, timestamp int64, text string) Item {
	itemText := ""

	if received {
		itemText += "> "
	} else {
		itemText += "< "
	}

	itemText += time.Unix(0, timestamp).Format("15:04")
	itemText += " " + text

	return Item(itemText)
}

func (view *View) processAddressList() {
	view.addresses = view.control.GetAddresses()
	view.addressList.SetItems([]list.Item{})

	for i := range view.addresses {
		view.addressList.InsertItem(len(view.addressList.Items()), Item(view.addresses[i]))
	}

	view.addressIndex = 0
	view.addressList.Select(view.addressIndex)
}

func (view *View) processMessageList() {
	if len(view.addressList.Items()) > 0 {
		view.messages = view.control.GetMessages(view.addresses[view.addressIndex])
		view.messageList.SetItems([]list.Item{})

		for i := range view.messages {
			view.messageList.InsertItem(len(view.messageList.Items()), messageToItem(view.messages[i].Received, view.messages[i].Timestamp, view.messages[i].Text))
		}

		if len(view.messageList.Items()) > 0 {
			view.messageList.Select(len(view.messageList.Items()) - 1)
		}
	}
}

func (view *View) processListToggle() {
	view.listSelected = !view.listSelected
}

func (view *View) processInputEnter() {
	text := view.input.Value()

	if text != "" {
		if view.listSelected {
			view.addressChannels.AddAddress <- channels.ViewAddAddress{
				Address: text,
			}
		} else {
			if len(view.addresses) > 0 {
				view.messageChannels.SendMessage <- channels.ViewSendMessage{
					Address: view.addresses[view.addressIndex],
					Text:    text,
				}
			}
		}

		view.input.SetValue("")
	}
}

func (view *View) processListUp() {
	if view.listSelected {
		view.addressList.CursorUp()
		if view.addressIndex != view.addressList.Cursor() {
			view.addressIndex = view.addressList.Cursor()
			view.processMessageList()
		}
	} else {
		view.messageList.CursorUp()
	}
}

func (view *View) processListDown() {
	if view.listSelected {
		view.addressList.CursorDown()
		if view.addressIndex != view.addressList.Cursor() {
			view.addressIndex = view.addressList.Cursor()
			view.processMessageList()
		}
	} else {
		view.messageList.CursorDown()
	}
}

func (view *View) processWindowResize(msg tea.WindowSizeMsg) {
	view.width = msg.Width
	view.height = msg.Height

	inputHeight := 3
	containerHeight := view.height - inputHeight
	internalListHeight := containerHeight - 2

	leftWidth := 30
	rightWidth := view.width - leftWidth

	view.addressList.SetSize(leftWidth-2, internalListHeight)
	view.messageList.SetSize(rightWidth-2, internalListHeight)

	view.input.SetWidth(view.width - 6)
}

func (view *View) processRegisterAddress(data channels.ViewRegisterAddress) {
	view.addresses = append(view.addresses, data.Address)
	view.addressList.InsertItem(len(view.addressList.Items()), Item(data.Address))

	if len(view.addressList.Items()) == 1 {
		view.addressIndex = 0
		view.addressList.Select(0)
	}

	view.Update(nil)
}

func (view *View) processDeliverMessage(data channels.ViewDeliverMessage) {
	if view.addresses[view.addressIndex] != data.Address {
		return
	}

	view.messages = append(view.messages, utils.Message{Received: false, Timestamp: data.Timestamp, Text: data.Text})
	view.messageList.InsertItem(len(view.messageList.Items()), messageToItem(false, data.Timestamp, data.Text))

	if len(view.messageList.Items()) > 0 && view.messageList.Index() == len(view.messageList.Items())-2 {
		view.messageList.Select(len(view.messageList.Items()) - 1)
	}

}

func (view *View) processReceiveMessage(data channels.ViewReceiveMessage) {
	if view.addresses[view.addressIndex] != data.Address {
		return
	}

	view.messages = append(view.messages, utils.Message{Received: true, Timestamp: data.Timestamp, Text: data.Text})
	view.messageList.InsertItem(len(view.messageList.Items()), messageToItem(true, data.Timestamp, data.Text))

	if len(view.messageList.Items()) > 0 && view.messageList.Index() == len(view.messageList.Items())-2 {
		view.messageList.Select(len(view.messageList.Items()) - 1)
	}

}
