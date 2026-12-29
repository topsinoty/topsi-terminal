package main

import (
	"github.com/topsinoty/topsi-lib/go/wire"
	"github.com/topsinoty/topsi-terminal/bindings/application"
)

func init() {
	terminal := newTerminal()
	application.Exports.Show = wire.Serve0(terminal.show)
	application.Exports.Input = wire.Serve2(terminal.input)
	application.Exports.Finish = wire.Serve5(terminal.finish)
}

func main() {}
