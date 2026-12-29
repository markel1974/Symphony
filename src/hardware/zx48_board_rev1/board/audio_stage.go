package board

import (
	"github.com/markel1974/symphony/src/references"
)

// audio_stage.go — the analog audio section of the 48K board: the network
// between the ULA EAR/MIC/TAPE node (pin 28) and the speaker.
//
// It is part of the board, not a separate chip: the ULA only reports the
// node state (AudioOut, on change and once per frame) and the board turns
// it into sound. Node voltages per board issue, the RC response of the
// speaker network and the resampling to 44.1 kHz are in rc_node.go; DC
// blocking, gain and chunking for IAudioRender in output_chain.go.

// audioStage chains the node model and the output conditioning.
type audioStage struct {
	node *rcNode
	out  *outputChain
}

// newAudioStage builds the stage writing to player.
func newAudioStage(player references.IAudioRender) *audioStage {
	out := newOutputChain(player)
	return &audioStage{
		node: newRCNode(out.push),
		out:  out,
	}
}

// reset forgets the timeline and the output state; the next pinLevel
// starts a new timeline.
func (a *audioStage) reset() {
	a.node.reset()
	a.out.reset()
}

// pinLevel reports the EAR/MIC/TAPE node state from absolute T-state t on.
func (a *audioStage) pinLevel(t uint64, ear, mic, tape bool) {
	a.node.pinLevel(t, ear, mic, tape)
}

// setIssue selects the node voltage profile (2, 3 or 4).
func (a *audioStage) setIssue(issue uint8) {
	a.node.setIssue(issue)
}
