package gocui

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGraphicsImageID(t *testing.T) {
	id, ok := graphicsImageID("\x1b_Ga=T,U=1,i=1234,c=2;AAAA\x1b\\")
	assert.True(t, ok)
	assert.Equal(t, "1234", id)

	// Only the first chunk of an image names it.
	_, ok = graphicsImageID("\x1b_Gm=0,q=2;i=99\x1b\\")
	assert.False(t, ok)
}

func TestGraphicsPassThroughTmux(t *testing.T) {
	command := "\x1b_Ga=T,i=1;AAAA\x1b\\"

	t.Setenv("TMUX", "")
	assert.Equal(t, command, forTerminal(command))

	t.Setenv("TMUX", "/tmp/tmux-501/default,1,0")
	assert.Equal(t, "\x1bPtmux;\x1b\x1b_Ga=T,i=1;AAAA\x1b\x1b\\\x1b\\", forTerminal(command))
}
