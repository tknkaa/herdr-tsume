package main

import (
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"

	"github.com/tknkaa/herdr-tsume/tsume"
	"github.com/tknkaa/herdr-tsume/ui"
)

func main() {
	noBundled := func(int) (tsume.Problem, bool) { return tsume.Problem{}, false }
	if _, err := tea.NewProgram(ui.New(noBundled)).Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
