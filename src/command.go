package main

import (
	"strconv"
	"strings"

	"go.bytecodealliance.org/cm"

	"github.com/topsinoty/topsi-lib/go/types"
	"github.com/topsinoty/topsi-lib/go/wire"
	"github.com/topsinoty/topsi-terminal/modules/bindings/journal"
	"github.com/topsinoty/topsi-terminal/modules/bindings/process"
)

func (terminal *terminal) input(entered bool, text string) error {
	if !entered {
		return terminal.hold(text)
	}

	return terminal.run(text)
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

	return terminal.write(spawn(words) + "\n")
}

func spawn(words []string) string {
	started, err := wire.Take(process.Spawn(types.Arguments(cm.ToList(words[1:])), types.ID(words[0])))

	if err != nil {
		return wire.Described(err)
	}

	ended, err := wire.Take(process.Wait(started.Process))

	if err != nil {
		return wire.Described(err)
	}

	if ended.Code.None() {
		return reported(words[0], ended.End.String())
	}

	return output(ended.Text.Value()) + result(ended)
}

func reported(module, end string) string {
	if err := wire.Ended(journal.Record("program", module+" "+end)); err != nil {
		return end + "\nnot recorded in the journal: " + wire.Described(err)
	}

	return end
}

func output(text string) string {
	if text == "" {
		return ""
	}

	return strings.TrimSuffix(text, "\n") + "\n"
}

func result(ended process.WaitOutput) string {
	if code := ended.Code.Some(); code != nil {
		return "exit " + strconv.Itoa(int(*code))
	}

	return ended.End.String()
}
