//go:generate go run github.com/topsinoty/topsi-lib/go/cmd/bind
package main

import (
	"github.com/topsinoty/topsi-lib/go/wire"
	"github.com/topsinoty/topsi-terminal/modules/bindings/program"
)

func init() {
	program.Exports.Run = wire.Serve1(run)
}

func main() {}
