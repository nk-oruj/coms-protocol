package view

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

func (view *View) renderInput() string {
	if view.listSelected {
		view.input.Placeholder = "add a new address"
	} else {
		view.input.Placeholder = "type a message"
	}

	result := defaultStyle.Width(view.width - 2).Render(view.input.View())

	return result
}

func (view *View) renderAddressList(inputView string) string {
	inputHeight := lipgloss.Height(inputView)
	availableHeight := view.height - inputHeight

	activeFrame := activeStyle.GetVerticalFrameSize()
	defaultFrame := defaultStyle.GetVerticalFrameSize()

	var result string
	if view.listSelected {
		result = activeStyle.Width(30).Height(availableHeight - activeFrame).Render(view.addressList.View())
	} else {
		result = defaultStyle.Width(30).Height(availableHeight - defaultFrame).Render(view.addressList.View())
	}

	return result
}

func (view *View) renderMessageList(inputView string) string {
	inputHeight := lipgloss.Height(inputView)
	availableHeight := view.height - inputHeight

	activeFrame := activeStyle.GetVerticalFrameSize()
	defaultFrame := defaultStyle.GetVerticalFrameSize()

	var result string
	if view.listSelected {
		result = defaultStyle.Width(view.width - 32).Height(availableHeight - defaultFrame).Render(view.messageList.View())
	} else {
		result = activeStyle.Width(view.width - 32).Height(availableHeight - activeFrame).Render(view.messageList.View())
	}

	return result
}

func (view *View) renderView(fullView string) tea.View {
	teaView := tea.NewView(fullView)

	if !view.input.VirtualCursor() {
		teaView.Cursor = view.input.Cursor()
	}

	teaView.AltScreen = true

	return teaView
}
