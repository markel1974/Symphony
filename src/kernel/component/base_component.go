package component

import (
	"fmt"
	"io"
	"strconv"

	"github.com/markel1974/symphony/src/kernel/interfaces"
	"github.com/markel1974/symphony/src/kernel/process"
	"github.com/markel1974/symphony/src/references"
)

// propertiesId is a constant string used as a key to reference component properties in state maps.
const propertiesId = "properties"

// childrenId is a constant key used to reference or identify child components in a hierarchical structure.
const childrenId = "children"

// detailsId is a constant used as a key to store or retrieve details of a component in a state map.
const detailsId = "details"

// BaseComponent provides a base implementation for composed components with properties, commands, and hierarchical structure.
type BaseComponent struct {
	cmd        interfaces.ICommand
	id         string
	name       string
	instance   int
	hardwareId string
	factory    references.IComponentFactory
	parent     references.IComponent
	node       references.INode
	properties *Properties
	commands   *Commands
}

// NewBaseComponent creates a new instance of BaseComponent with a unique Id, name, label, and initialized properties and commands.
func NewBaseComponent() *BaseComponent {
	bc := &BaseComponent{
		id:         "",
		hardwareId: "",
		factory:    nil,
		name:       "",
		instance:   0,
		properties: NewProperties(),
		commands:   NewCommands(),
		cmd:        nil,
	}
	return bc
}

func (bc *BaseComponent) Register(f references.IComponentFactory, parent references.IComponent, name string, instance int, component references.IComponent, hardwareId string) {
	bc.factory = f
	bc.parent = parent
	bc.name = name
	bc.instance = instance
	bc.hardwareId = hardwareId
	bc.id = bc.hardwareId

	commandName := bc.name
	if instance > 0 {
		commandName += "." + strconv.Itoa(instance)
	}
	bc.cmd = process.NewCommand(commandName, interfaces.CommandTypeDirectory, nil, false, nil)
	bc.cmd.SetHelp("Directory "+commandName, "Directory "+commandName)
	if bc.properties != nil {
		_ = bc.cmd.AddCommand(bc.properties.CreateShellDump("dump"))
	}
	if parent != nil && parent.GetNode() != nil {
		pNode := parent.GetNode()
		bc.node = newNode(pNode, component)
		pNode.AddComponent(component)
		_ = parent.GetCommand().AddCommand(bc.cmd)
	} else {
		bc.node = newNode(nil, component)
	}
}

// GetName retrieves the name of the BaseComponent instance.
func (bc *BaseComponent) GetName() string {
	return bc.name
}

// GetId returns the unique identifier of the BaseComponent instance.
func (bc *BaseComponent) GetId() string {
	return bc.id
}

func (bc *BaseComponent) Parent() references.IComponent {
	return bc.parent
}

func (bc *BaseComponent) HardwareId() string {
	return bc.hardwareId
}

// GetFactory retrieves the INode instance associated with the BaseComponent.
func (bc *BaseComponent) GetFactory() references.IComponentFactory {
	return bc.factory
}

// GetNode retrieves the INode instance associated with the BaseComponent.
func (bc *BaseComponent) GetNode() references.INode {
	return bc.node
}

// Unregister removes the specified component from the parent's node, detaching their hierarchical relationship.
func (bc *BaseComponent) Unregister(component references.IComponent) {
	bc.node.RemoveComponent(component)
}

// GetChildren retrieves all child components of the current BaseComponent by traversing its associated node hierarchy.
func (bc *BaseComponent) GetChildren() []references.IComponent {
	var children []references.IComponent
	for _, child := range bc.node.GetChildren() {
		children = append(children, child.GetComponent())
	}
	return children
}

// GetChildByHardwareId retrieves a child component by its unique identifier. Returns nil if no child with the specified Id exists.
func (bc *BaseComponent) GetChildByHardwareId(id string) references.IComponent {
	for _, child := range bc.node.GetChildren() {
		hwId := child.GetComponent().HardwareId()
		if hwId == id {
			return child.GetComponent()
		}
	}
	return nil
}

// GetComponentPath navigates the node structure using the specified path and returns the associated component, or nil if not found.
func (bc *BaseComponent) GetComponentPath(path string) references.IComponent {
	component := bc.node.Traverse(path)
	return component
}

// PropertyAdd registers a new property to the BaseComponent with the specified Id, description, read-only flag, getter, and setter.
func (bc *BaseComponent) PropertyAdd(id string, desc string, ro bool, get interface{}, set interface{}) {
	p := NewPropertyInfo(id, desc, ro, get, set)
	for _, c := range p.CreateShellCommand() {
		_ = bc.cmd.AddCommand(c)
	}
	bc.properties.Add(p)
}

// PropertyGet retrieves the value of the specified property by its name. It returns the value and an error, if any occur.
func (bc *BaseComponent) PropertyGet(prop string) (interface{}, error) {
	v, err := bc.properties.GetProperty(prop)
	if err != nil {
		return nil, err
	}
	return v, nil
}

// PropertyPath retrieves the value of a specified property from a component located at a given path in the node hierarchy.
// Returns the property value and an error if the path or property is invalid.
func (bc *BaseComponent) PropertyPath(path string, prop string) (interface{}, error) {
	component := bc.node.Traverse(path)
	if component == nil {
		return nil, fmt.Errorf("component %s not found", path)
	}
	v, err := component.PropertyGet(prop)
	if err != nil {
		return nil, err
	}
	return v, nil
}

// PropertySet updates the value of a specified property if it exists. Returns an error if the update fails.
func (bc *BaseComponent) PropertySet(prop string, value interface{}) error {
	if err := bc.properties.SetProperty(prop, value); err != nil {
		return err
	}
	return nil
}

// PropertySetPath sets a specific property value of a component identified by its path. Returns an error if the component is not found or setting the property fails.
func (bc *BaseComponent) PropertySetPath(path string, prop string, val interface{}) error {
	component := bc.node.Traverse(path)
	if component == nil {
		return fmt.Errorf("component %s not found", path)
	}
	err := component.PropertySet(prop, val)
	return err
}

// Dump retrieves and returns the complete state of the component's properties as a map. Returns an error if dumping fails.
func (bc *BaseComponent) Dump() (map[string]interface{}, error) {
	state, err := bc.properties.Dump()
	if err != nil {
		return state, err
	}
	return state, nil
}

// DumpPath retrieves and returns the state of a component at a specified path in the node hierarchy. Returns an error if not found.
func (bc *BaseComponent) DumpPath(path string) (map[string]interface{}, error) {
	component := bc.node.Traverse(path)
	if component == nil {
		return nil, fmt.Errorf("component %s not found", path)
	}
	d, err := component.Dump()
	return d, err
}

// DumpAll traverses the entire component tree, dumping the state of each component into a nested map structure. It returns the map and any error that occurs.
func (bc *BaseComponent) DumpAll() (map[string]interface{}, error) {
	rootMap := make(map[string]interface{})
	if err := bc.dump(bc.node.GetComponent(), rootMap); err != nil {
		return nil, err
	}
	return rootMap, nil
}

// Restore reinstates the internal state of the BaseComponent using the provided state map. Returns an error if unsuccessful.
func (bc *BaseComponent) Restore(state map[string]interface{}) error {
	if err := bc.properties.Restore(state); err != nil {
		return err
	}
	return nil
}

// RestorePath restores the state of a component found at the given path using the provided data map.
// Returns an error if the component is not found or if the restoration process fails.
func (bc *BaseComponent) RestorePath(path string, d map[string]interface{}) error {
	component := bc.node.Traverse(path)
	if component == nil {
		return fmt.Errorf("component %s not found", path)
	}
	err := component.Restore(d)
	if err != nil {
		return err
	}
	return nil
}

// RestoreAll restores the entire state of all components in the hierarchy from the given state map. Returns an error if failed.
func (bc *BaseComponent) RestoreAll(state map[string]interface{}) error {
	if err := bc.restore(bc.node.GetComponent(), state); err != nil {
		return err
	}
	return nil
}

// GetCommand returns the shell.Command instance associated with the current BaseComponent.
func (bc *BaseComponent) GetCommand() interfaces.ICommand {
	return bc.cmd
}

// CommandAdd registers a new command with an identifier, description, and implementation; returns an error if the id exists.
func (bc *BaseComponent) CommandAdd(id string, desc string, cmd interface{}) error {
	c := NewCommand(id, desc, cmd)
	if err := bc.commands.Add(c); err != nil {
		return err
	}
	if err := bc.cmd.AddCommand(c.CreateShellCommand()); err != nil {
		return err
	}
	return nil
}

// CommandExec executes the specified command with the given arguments and returns the result or an error if execution fails.
func (bc *BaseComponent) CommandExec(cmd string, args ...string) (interface{}, error) {
	d, err := bc.commands.Exec(cmd, args)
	if err != nil {
		return nil, err
	}
	return d, nil
}

// CommandExecPath executes a command on a component located at the specified path, passing optional arguments to it.
func (bc *BaseComponent) CommandExecPath(path string, cmd string, args ...string) (interface{}, error) {
	component := bc.node.Traverse(path)
	if component == nil {
		return nil, fmt.Errorf("component %s not found", path)
	}
	d, err := component.CommandExec(cmd, args...)
	return d, err
}

// CommandDocumentation recursively collects command documentation for the current component and its children.
func (bc *BaseComponent) CommandDocumentation(data map[string]interface{}) {
	data[bc.GetId()] = bc.commands.Documentation()
	for _, child := range bc.node.GetChildren() {
		child.GetComponent().CommandDocumentation(data)
	}
}

// Print generates a textual representation of the component and its children, writing it to the provided writer.
// w is the io.Writer where output is written, indent specifies the indentation level, and showComponents toggles type display.
func (bc *BaseComponent) Print(w io.Writer, indent string, showComponents bool) {
	_, _ = fmt.Fprintf(w, "%s%s", indent, bc.GetId())
	if showComponents {
		_, _ = fmt.Fprintf(w, " (%T)", bc.node.GetComponent())
	}
	_, _ = fmt.Fprintln(w)
	for _, child := range bc.node.GetChildren() {
		child.GetComponent().Print(w, indent+"  ", showComponents)
	}
}

// KeyboardSetCommand sets the command associated with the component's keyboard input.
func (bc *BaseComponent) KeyboardSetCommand(cmd string) {

}

// GetText returns the component text as bytes.
func (bc *BaseComponent) GetText() []byte {
	//Nothing to do
	return nil
}

// AdaptText returns r unchanged.
func (bc *BaseComponent) AdaptText(r rune) rune {
	return r
}

// dump recursively extracts and organizes the state of a component and its children into a hierarchical map structure.
// It handles component properties and child relationships and returns an error if a component state fails to dump.
func (bc *BaseComponent) dump(component references.IComponent, state map[string]interface{}) error {
	if component == nil {
		return nil
	}
	id := component.GetId()
	if len(id) == 0 {
		return nil
	}
	componentState, err := component.Dump()
	if err != nil {
		return err
	}
	componentSegment := make(map[string]interface{})
	state[id] = componentSegment
	componentSegment[detailsId] = map[string]interface{}{
		"id": component.GetId(),
	}
	if len(componentState) > 0 {
		componentSegment[propertiesId] = componentState
	}
	if children := component.GetChildren(); len(children) > 0 {
		childrenSegment := make(map[string]interface{})
		componentSegment[childrenId] = childrenSegment
		for _, child := range children {
			if err = bc.dump(child, childrenSegment); err != nil {
				return err
			}
		}
	}
	return nil
}

// restore restores the state of the provided component from the given state map recursively, handling children and properties.
// Returns an error if the restoration process encounters any issues.
func (bc *BaseComponent) restore(component references.IComponent, state map[string]interface{}) error {
	if component == nil {
		return nil
	}
	id := component.GetId()
	if len(id) == 0 {
		return nil
	}
	componentI, ok := state[id]
	if !ok {
		return nil
	}
	componentSegment, ok := componentI.(map[string]interface{})
	if !ok || componentSegment == nil {
		return fmt.Errorf("error restoring component %s: %s", id, "missing component node")
	}
	detailsI, ok := componentSegment[detailsId]
	if !ok {
		return fmt.Errorf("error restoring component %s: %s", id, "missing detail node")
	}
	detailsSegment, ok := detailsI.(map[string]interface{})
	if !ok || detailsSegment == nil {
		return fmt.Errorf("error restoring component %s: %s", id, "unknown details node")
	}
	//TODO Details Handler
	if propertiesI, ok := componentSegment[propertiesId]; ok {
		if propertiesSegment, ok := propertiesI.(map[string]interface{}); ok && len(propertiesSegment) > 0 {
			if err := component.Restore(propertiesSegment); err != nil {
				return fmt.Errorf("error restoring component %s: %w", id, err)
			}
		}
	}
	if childrenI, ok := componentSegment[childrenId]; ok {
		childrenSegment, ok := childrenI.(map[string]interface{})
		if !ok {
			return fmt.Errorf("error restoring component %s: %s", id, "unknown children node")
		}
		for _, child := range component.GetChildren() {
			if err := bc.restore(child, childrenSegment); err != nil {
				return err
			}
		}
	}
	return nil
}

// Restore reconstructs an IComponent with its hierarchical state using a factory, parentComponent, and a state map.
// It returns the restored IComponent or an error if the process fails.
func Restore(factory references.IComponentFactory, parentComponent references.IComponent, component references.IComponent, state map[string]interface{}) (references.IComponent, error) {
	var root references.IComponent
	for x := 0; x < 3; x++ {
		var err error
		if root, err = _restore(x, factory, parentComponent, component, state); err != nil {
			return nil, err
		}
	}
	return root, nil
}

// _restore reconstructs an IComponent and its hierarchy from a serialized state using the provided component factory.
// It initializes a component if nil, restores its properties and child components, and handles state validation.
// Returns the restored component or any error encountered during the restoration process.
func _restore(step int, factory references.IComponentFactory, parentComponent references.IComponent, component references.IComponent, s map[string]interface{}) (references.IComponent, error) {
	if step == 0 {
		if component != nil {
			return nil, fmt.Errorf("error restoring component: %s already exists", component.GetId())
		}
		keys, err := GetSegmentKeys(s)
		if err != nil {
			return nil, err
		}
		if len(keys) != 1 {
			return nil, fmt.Errorf("error restoring component: %s", "invalid key")
		}
		data := keys[0]
		label, id, instance, err := ComponentData(data)
		if err != nil {
			return nil, err
		}
		if component, err = factory.Create(parentComponent, label, id, instance); err != nil {
			return nil, err
		}
	} else if step == 1 {
		if component == nil {
			return nil, fmt.Errorf("error restoring component: nil component")
		}
		if err := component.Connect(); err != nil {
			return nil, err
		}
	}

	id := component.GetId()
	if len(id) == 0 {
		return nil, fmt.Errorf("error restoring component: %s", "missing component id")
	}
	stateI := s[id]
	if stateI == nil {
		return nil, fmt.Errorf("error restoring component %s: %s", id, "missing component node")
	}

	if step == 2 {
		//TODO Details Handler
		//detailsSegment, err := GetSegment(detailsId, stateI)
		//if err != nil {
		//	return nil, err
		//}
		if propertiesSegment, _ := GetSegment(propertiesId, stateI); len(propertiesSegment) > 0 {
			if err := component.Restore(propertiesSegment); err != nil {
				return nil, fmt.Errorf("error restoring component %s: %w", id, err)
			}
		}
	}

	if component.Internal() {
		return component, nil
	}

	if childrenSegment, _ := GetSegment(childrenId, stateI); len(childrenSegment) > 0 {
		for k, childI := range childrenSegment {
			if childI == nil {
				continue
			}
			child, ok := childI.(map[string]interface{})
			if !ok {
				return nil, fmt.Errorf("error restoring component %s: %s", id, "unknown children node")
			}
			fullChild := map[string]interface{}{k: child}
			c := component.GetChildByHardwareId(k)
			if _, err := _restore(step, factory, component, c, fullChild); err != nil {
				return nil, err
			}
		}
	}
	return component, nil
}
