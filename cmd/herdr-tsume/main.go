package main

import (
	"fmt"
	"math/rand/v2"
	"os"

	tea "charm.land/bubbletea/v2"

	"github.com/tknkaa/herdr-tsume/internal/problems"
	"github.com/tknkaa/herdr-tsume/internal/tsume"
	"github.com/tknkaa/herdr-tsume/internal/ui"
)

func main() {
	sets, err := problems.Load()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	bundled := func(plies int) (tsume.Problem, bool) {
		set := sets[plies]
		if len(set) == 0 {
			return tsume.Problem{}, false
		}
		return set[rand.IntN(len(set))], true
	}
	if _, err := tea.NewProgram(ui.New(bundled)).Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
