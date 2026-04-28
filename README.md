# coms protocol

### setup
1. install [golang](https://go.dev)
2. install and setup [yggdrasil network](https://yggdrasil-network.github.io)
3. clone this repository `git clone https://github.com/nk-oruj/coms-protocol.git`
4. run `make build` inside the directory to compile `main` executable

### usage
- terminal view consists of an address panel, message panel, and an input bar below them
- use `tab` to toggle the focus on the either panel
- use `ctrl+c` to quit the program
- input bar registers textual key inputs
- press `enter` to submit the input bar value
- press `backspace` to clear the collected key inputs
- if address panel is focused, the submited input value is added as a new address in the address list
- if message panel is focused, the submited input value is sent as a message to the selected address in the address list
- `up` and `down` keys move through the list on the focused panel
- if address panel is focused, the keys move through the address list and open messages with the selected address in the message panel
- if message panel is focused, the keys move through the message history and page it accordingly

### dependencies
- [golang](https://go.dev)
- [golang bubble tea](https://pkg.go.dev/charm.land/bubbletea/v2)