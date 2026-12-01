package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var DiffRendererKittyGraphics = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "A diff renderer's kitty graphics commands are not shown as text, even on a line longer than other lines may be",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(cfg *config.AppConfig) {
		// A fake renderer that sends an image of 100 KB in front of the row
		// that would show it, past the 64 KB at which other lines are cut.
		cfg.GetUserConfig().Git.DiffRenderers = []config.DiffRendererConfig{
			{Command: `cat >/dev/null; ` +
				`printf '\033_Ga=T,U=1,f=100,q=2,i=7,c=1,r=1;'; ` +
				`head -c 102400 /dev/zero | tr '\0' A; ` +
				`printf '\033\\IMAGE ROW\nafter\n'`},
		}
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file1", "one\n")
		shell.Commit("one")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			Lines(
				Contains("one").IsSelected(),
			)

		t.Views().Main().
			ContainsLines(
				Equals("IMAGE ROW"),
				Equals("after"),
			)
	},
})
