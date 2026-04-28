package control

import "coms/source/utils"

func (control *Control) GetAddresses() []string {
	addresses := make([]string, len(control.data.Addresses))
	for i := range control.data.Addresses {
		addresses[i] = control.data.Addresses[i].Address
	}

	return addresses
}

func (control *Control) GetMessages(address string) []utils.Message {
	for i := range control.data.Addresses {
		if control.data.Addresses[i].Address == address {
			return control.data.Addresses[i].Messages
		}
	}

	return []utils.Message{}
}

func (control *Control) HasAddress(address string) bool {
	for i := range control.data.Addresses {
		if control.data.Addresses[i].Address == address {
			return true
		}
	}

	return false
}
