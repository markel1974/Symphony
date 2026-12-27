package xvi

import (
	"github.com/markel1974/symphony/src/kernel/interfaces"
	"github.com/markel1974/symphony/src/kernel/process"
)

// CreateXVI initializes and returns a new command for the XVI process setup and execution.
func CreateXVI() *process.Command {
	onCreate := func(process interfaces.IUserProcess, args []string) error {
		p := NewXVI()
		p.Setup(process, args)
		p.Start()
		return nil
	}
	root := process.NewCommand("xvi", interfaces.CommandTypeFile, nil, true, onCreate)
	root.SetHelp("xvi [file] - vi text editor", "xvi [file]\n"+
		"Normal: h j k l w b e 0 ^ $ gg G, i a I A o O, x X D C s r J, d c y + motion, dd cc yy, p P, u, /text ?text n N, counts (3dd)\n"+
		"Ex: :w [file] :q :q! :wq :x :e[!] [file] :N :$ - ESC or Ctrl-C returns to normal mode")
	return root
}
