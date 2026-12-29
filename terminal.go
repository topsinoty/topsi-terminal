package main

import (
	"go.bytecodealliance.org/cm"

	"github.com/topsinoty/topsi-lib/go/types"
	"github.com/topsinoty/topsi-lib/go/wire"
	"github.com/topsinoty/topsi-terminal/bindings/display"
)

type terminal struct {
	shown    types.Surface
	recalled bool
	running  types.ProcessID
}

func newTerminal() *terminal {
	return &terminal{shown: types.Surface{Title: "Terminal", Field: field("")}}
}

func field(line string) cm.Option[types.Field] {
	return cm.Some(types.Field{Label: "Command line", Text: line})
}

func (terminal *terminal) show() wire.Unit {
	if err := terminal.recall(); err != nil {
		return wire.Done(err)
	}

	return wire.Done(terminal.draw(terminal.shown))
}

func (terminal *terminal) recall() error {
	if terminal.recalled {
		return nil
	}

	held, err := wire.Take(display.Recall())

	if err != nil {
		return err
	}

	if surface := held.Some(); surface != nil {
		terminal.shown = *surface
	}

	terminal.recalled = true

	return nil
}

func (terminal *terminal) draw(next types.Surface) error {
	err := wire.Ended(display.Draw(next))

	if err == nil {
		terminal.shown = next
	}

	return err
}

func (terminal *terminal) hold(line string) error {
	next := terminal.shown
	next.Field = field(line)

	return terminal.draw(next)
}

func (terminal *terminal) write(text string) error {
	next := terminal.shown
	next.Text += text

	return terminal.draw(next)
}
