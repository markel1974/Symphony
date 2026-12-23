package messages

import "github.com/markel1974/symphony/src/kernel/interfaces"

type MessageExitRequested struct {
	interfaces.IMessage
}

func NewMessageExitRequested(source int, destination int) *MessageExitRequested {
	return &MessageExitRequested{
		IMessage: interfaces.NewMessageNoAck(source, destination, interfaces.MessageTypeExitRequested),
	}
}

type MessageProcessQuitRequested struct {
	interfaces.IMessage
}

func NewMessageProcessQuitRequested(source int, destination int) *MessageProcessQuitRequested {
	return &MessageProcessQuitRequested{
		IMessage: interfaces.NewMessageNoAck(source, destination, interfaces.MessageTypeProcessQuitRequested),
	}
}
