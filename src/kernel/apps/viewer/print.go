package viewer

import (
	"github.com/markel1974/symphony/src/kernel/interfaces"
	"github.com/markel1974/symphony/src/kernel/process"
)

// Print displays text content from a container and refreshes its rendered output through a user process.
type Print struct {
	process   interfaces.IUserProcess
	data      []byte
	container IView
}

// NewPrint creates a Viewer that reads display data from the provided container.
func NewPrint(container IView) *Print {
	plt := &Print{
		data:      nil,
		container: container,
	}
	return plt
}

// Setup assigns the user process and registers key, timer, and paint callbacks.
func (plt *Print) Setup(process interfaces.IUserProcess) {
	plt.process = process
	plt.process.SetOnPaint(plt.onPaint)
}

// Start creates a recurring timer to refresh the viewer.
func (plt *Print) Start() {
	plt.process.PaintRequest()
}

// onPaint renders the viewer data to the surface as 40-column rows, converting screen codes to ASCII runes.
func (plt *Print) onPaint(surface interfaces.ISurface) {
	rows, col := 0, 0
	plt.data = plt.container.GetText()
	for x, v := range plt.data {
		if (x % 40) == 0 {
			col = 0
			rows++
		}
		surface.Draw(rows, col, plt.container.AdaptText(rune(v)))
		col++
	}
	plt.process.SetQuit()
}

// CreatePrint creates a viewer command that displays text from the provided container.
func CreatePrint(container IView) interfaces.ICommand {
	run := func(process interfaces.IUserProcess, args []string) error {
		plt := NewPrint(container)
		plt.Setup(process)
		plt.Start()
		return nil
	}
	root := process.NewCommand("print", interfaces.CommandTypeFile, nil, true, run)
	root.SetHelp("Print", "Print")
	return root
}
