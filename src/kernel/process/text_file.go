package process

import (
	"github.com/markel1974/symphony/src/kernel/interfaces"
)

// TextFile is a file node of the virtual file system created by the user (e.g. with xvi).
// Its text content is the command script: when the file contains Go code it is compiled
// and executed by the process VM like any other script command (entry point "main").
// The dedicated type marks the node as user-editable even while its content is empty.
type TextFile struct {
	*Command
}

// NewTextFile creates a new text file node with the given name and content.
func NewTextFile(name string, content string) *TextFile {
	t := &TextFile{Command: NewCommand(name, interfaces.CommandTypeFile, nil, false, nil)}
	t.SetHelp("text file", "text file")
	t.SetScript(content)
	return t
}

// Content returns the text content of the file.
func (t *TextFile) Content() string {
	return t.Script()
}

// SetContent replaces the text content of the file.
func (t *TextFile) SetContent(content string) {
	t.SetScript(content)
}
