package gocui

import (
	"os"
	"strings"
)

// sendGraphics writes the kitty graphics commands that views were given (see
// escapeInterpreter.graphics) to the terminal, before the screen shows the
// placeholder cells that place their images. Headless, they are dropped.
func (g *Gui) sendGraphics() {
	var commands strings.Builder
	for _, v := range g.views {
		for _, command := range v.TakeGraphics() {
			if id, ok := graphicsImageID(command); ok {
				g.graphicsImageIDs.Add(id)
			}
			commands.WriteString(forTerminal(command))
		}
	}
	if commands.Len() > 0 && g.colorSchemeTty != nil {
		// A failed write fails the screen's own write right after it, which
		// reports it.
		_, _ = g.colorSchemeTty.Write([]byte(commands.String()))
	}
}

// deleteGraphics frees the terminal's copies of the images sent, which it
// would otherwise keep after lazygit exits.
func (g *Gui) deleteGraphics() {
	if g.colorSchemeTty == nil || g.graphicsImageIDs.Len() == 0 {
		return
	}
	var commands strings.Builder
	for _, id := range g.graphicsImageIDs.ToSlice() {
		commands.WriteString(forTerminal("\x1b_Ga=d,d=I,q=2,i=" + id + "\x1b\\"))
	}
	_, _ = g.colorSchemeTty.Write([]byte(commands.String()))
}

// graphicsImageID is the image id (the i key) of a graphics command; only the
// first chunk of an image's data carries it.
func graphicsImageID(command string) (string, bool) {
	control, _, _ := strings.Cut(strings.TrimPrefix(command, "\x1b_G"), ";")
	for key := range strings.SplitSeq(control, ",") {
		if id, ok := strings.CutPrefix(key, "i="); ok {
			return id, true
		}
	}
	return "", false
}

// forTerminal wraps a command for tmux to pass through, which it does only
// with `allow-passthrough on`.
func forTerminal(command string) string {
	if os.Getenv("TMUX") == "" {
		return command
	}
	return "\x1bPtmux;" + strings.ReplaceAll(command, "\x1b", "\x1b\x1b") + "\x1b\\"
}
