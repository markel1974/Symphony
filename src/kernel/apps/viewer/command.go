package viewer

import (
	"strings"

	"github.com/markel1974/symphony/src/kernel/interfaces"
	"github.com/markel1974/symphony/src/kernel/process"
)

// CreateCommand creates a print command that sends joined arguments to the view's keyboard command handler.
func CreateCommand(container IView) interfaces.ICommand {
	run := func(process interfaces.IUserProcess, args []string) error {
		data := strings.Join(args, " ")
		container.KeyboardSetCommand(data)
		return nil
	}
	root := process.NewCommand("command", interfaces.CommandTypeFile, nil, false, run)
	root.SetHelp("Command", "Command")
	return root
}
