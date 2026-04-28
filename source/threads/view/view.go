package view

import (
	"coms/source/channels"
	"coms/source/threads/control"
	"coms/source/utils"

	"charm.land/bubbles/v2/list"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

type View struct {
	addressList  list.Model
	messageList  list.Model
	input        textinput.Model
	listSelected bool

	width  int
	height int

	control         *control.Control
	addressChannels *channels.ViewAddressChannels
	messageChannels *channels.ViewMessageChannels

	addresses    []string
	messages     []utils.Message
	addressIndex int
}

func SetupView(
	control *control.Control,
	addressChannels *channels.ViewAddressChannels,
	messageChannels *channels.ViewMessageChannels) *View {

	return &View{
		addressList:  list.New([]list.Item{}, SimpleDelegate{}, 20, 10),
		messageList:  list.New([]list.Item{}, SimpleDelegate{}, 50, 10),
		input:        textinput.New(),
		listSelected: false,

		width:  0,
		height: 0,

		control:         control,
		addressChannels: addressChannels,
		messageChannels: messageChannels,
	}
}

func (view View) Init() tea.Cmd {
	return view.waitForEvent()
}

func (view View) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	view.input, _ = view.input.Update(msg)

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c":
			return view, tea.Quit

		case "tab":
			view.processListToggle()
			return view, nil

		case "enter":
			view.processInputEnter()
			return view, nil

		case "up":
			view.processListUp()
			return view, nil

		case "down":
			view.processListDown()
			return view, nil

		}
	case tea.WindowSizeMsg:
		view.processWindowResize(msg)
		return view, nil

	case channels.ViewRegisterAddress:
		view.processRegisterAddress(msg)
		return view, view.waitForEvent()

	case channels.ViewDeliverMessage:
		view.processDeliverMessage(msg)
		return view, view.waitForEvent()

	case channels.ViewReceiveMessage:
		view.processReceiveMessage(msg)
		return view, view.waitForEvent()
	}

	return view, nil
}

func (view View) View() tea.View {
	inputView := view.renderInput()

	addressView := view.renderAddressList(inputView)
	messageView := view.renderMessageList(inputView)

	mainView := lipgloss.JoinHorizontal(lipgloss.Top, addressView, messageView)
	fullView := lipgloss.JoinVertical(lipgloss.Left, mainView, inputView)

	result := view.renderView(fullView)

	return result
}

func (view *View) Run(quit chan struct{}) {
	view.processAddressList()
	view.processMessageList()

	view.configureList(&view.addressList, "addresses")
	view.configureList(&view.messageList, "messages")

	view.input.Focus()

	_, err := tea.NewProgram(view).Run()
	if err != nil {
		panic(err)
	}

	quit <- struct{}{}
}
