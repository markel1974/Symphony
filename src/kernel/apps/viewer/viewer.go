package viewer

import (
	"bytes"

	"github.com/markel1974/symphony/src/kernel/interfaces"
	"github.com/markel1974/symphony/src/kernel/process"
)

// IContainer provides access to text content as a byte slice.
type IContainer interface {
	GetText() []byte

	AdaptText(rune) rune

	KeyboardSetCommand(cmd string)
}

// Viewer displays text content from a container and refreshes its rendered output through a user process.
type Viewer struct {
	process   interfaces.IUserProcess
	data      []byte
	container IContainer
}

// NewViewer creates a Viewer that reads display data from the provided container.
func NewViewer(container IContainer) *Viewer {
	plt := &Viewer{
		data:      nil,
		container: container,
	}
	return plt
}

// Setup assigns the user process and registers key, timer, and paint callbacks.
func (plt *Viewer) Setup(process interfaces.IUserProcess) {
	plt.process = process
	plt.process.SetOnKey(plt.onKey)
	plt.process.SetOnTimer(plt.onTimer)
	plt.process.SetOnPaint(plt.onPaint)
}

// Start creates a recurring timer to refresh the viewer.
func (plt *Viewer) Start() {
	plt.process.CreateTimer(0, 300, -1)
}

// onKey handles keyboard input for the viewer.
func (plt *Viewer) onKey(_ int, key rune) {
	plt.container.KeyboardSetCommand(string(key))
	//plt.container.KeyboardSetKey(false, int(key))
	//TODO
	//interval := math.Abs(plt.maxVal - plt.minVal)
	//scale := (interval * 10) / 100
	//switch key {
	//case 'a', '+':
	//	plt.auto = false
	//		plt.maxVal += scale
	//		plt.minVal -= scale
	//	case 'z', '-':
	//		plt.auto = false
	//		plt.maxVal -= scale
	//		plt.minVal += scale
	//	case 'r':
	//		plt.auto = !plt.auto
	//	}
}

// onTimer refreshes viewer data from the container and requests repaint when the content changes.
func (plt *Viewer) onTimer(_ int, _ int) {
	b := plt.container.GetText()
	bLen := len(b)
	if bLen < len(plt.data) {
		if v := bytes.Compare(b, plt.data[:bLen]); v == 0 {
			return
		}
	}
	plt.data = b
	plt.process.PaintRequest()
}

// onPaint renders the viewer data to the surface as 40-column rows, converting screen codes to ASCII runes.
func (plt *Viewer) onPaint(surface interfaces.ISurface) {
	rows, col := 0, 0
	for x, v := range plt.data {
		if (x % 40) == 0 {
			col = 0
			rows++
		}
		surface.Draw(rows, col, plt.container.AdaptText(rune(v)))
		col++
	}
}

// CreateViewer creates a viewer command that displays text from the provided container.
func CreateViewer(container IContainer) interfaces.ICommand {
	run := func(process interfaces.IUserProcess, args []string) error {
		plt := NewViewer(container)
		plt.Setup(process)
		plt.Start()
		return nil
	}
	root := process.NewCommand("viewer", interfaces.CommandTypeFile, nil, true, run)
	root.SetHelp("Viewer", "Viewer")
	return root
}
