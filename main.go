package main

import (
	"github.com/topsinoty/topsi-lib/go/wire"
	"github.com/topsinoty/topsi-terminal/bindings/application"
)

func init() {
	application.Exports.Show = wire.Serve0(show)
	application.Exports.Input = wire.Serve2(input)
	application.Exports.Finish = wire.Serve4(finish)
}

func main() {}
