package main

import (
	"errors"
	"strconv"
	"strings"

	"go.bytecodealliance.org/cm"

	"github.com/topsinoty/topsi-lib/go/types"
	"github.com/topsinoty/topsi-lib/go/values"
	"github.com/topsinoty/topsi-lib/go/wire"
	displaymanager "github.com/topsinoty/topsi-terminal/bindings/display-manager"
	"github.com/topsinoty/topsi-terminal/bindings/loader"
)

func (terminal *terminal) input(entered bool, text string) wire.Unit {
	if err := terminal.recall(); err != nil {
		return wire.Done(err)
	}

	if !entered || terminal.running != "" {
		return wire.Done(terminal.hold(text))
	}

	return wire.Done(terminal.run(text))
}

func (terminal *terminal) run(line string) error {
	next := terminal.shown
	next.Text += "$ " + line + "\n"
	next.Field = field("")

	if err := terminal.draw(next); err != nil {
		return err
	}

	words := strings.Fields(line)

	if len(words) == 0 {
		return nil
	}

	process, err := wire.Take(loader.Launch(types.Arguments(cm.ToList(words[1:])), types.ID(words[0])))

	if errors.Is(err, values.Missing) {
		return terminal.open(words[0])
	}

	if err != nil {
		return terminal.write(wire.Described(err) + "\n")
	}

	terminal.running = process

	return nil
}

func (terminal *terminal) open(application string) error {
	if _, err := wire.Take(displaymanager.Open(types.ID(application))); err != nil {
		return terminal.write(wire.Described(err) + "\n")
	}

	return nil
}

func (terminal *terminal) finish(
	code cm.Option[int32],
	outcome cm.Option[types.Outcome],
	process types.ProcessID,
	reason cm.Option[types.Reason],
	text cm.Option[string],
) wire.Unit {
	if process != terminal.running {
		return wire.Done(nil)
	}

	terminal.running = ""

	return wire.Done(terminal.write(line(text.Value()) + result(code, outcome, reason) + "\n"))
}

func line(text string) string {
	if text == "" {
		return ""
	}

	return strings.TrimSuffix(text, "\n") + "\n"
}

func result(code cm.Option[int32], outcome cm.Option[types.Outcome], reason cm.Option[types.Reason]) string {
	if exited := code.Some(); exited != nil {
		return "exit " + strconv.Itoa(int(*exited))
	}

	if refused := reason.Some(); refused != nil {
		return wire.Described(values.Reason(*refused))
	}

	if ended := outcome.Some(); ended != nil {
		return wire.Described(values.Ending(*ended))
	}

	return wire.Described(values.Unknown)
}
