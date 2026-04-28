package main

import (
	"coms/source/channels"
	"coms/source/threads/control"
	"coms/source/threads/service"
	"coms/source/threads/view"
	"coms/source/utils"
)

func main() {
	config := utils.LoadConfig()
	if config == nil {
		utils.Logf("utils panic: failed loading config")
		return
	}

	data := utils.LoadData()
	if data == nil {
		utils.Logf("utils panic: failed loading data")
		return
	}

	viewAddressChannels := channels.CreateViewAddressChannels()
	viewMessageChannels := channels.CreateViewMessageChannels()
	serviceMessageChannels := channels.CreateServiceMessageChannels()

	control := control.SetupControl(data, viewAddressChannels, viewMessageChannels, serviceMessageChannels)
	service := service.SetupService(control, config, serviceMessageChannels)
	view := view.SetupView(control, viewAddressChannels, viewMessageChannels)

	quit := make(chan struct{})

	go control.Run()
	go service.Run(quit)
	go view.Run(quit)

	<-quit
}
