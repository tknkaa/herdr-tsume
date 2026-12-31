package problems

import (
	"fmt"
	"testing"

	"github.com/tknkaa/herdr-tsume/internal/tsume"
)

func TestBundledProblemsAreUnique(t *testing.T) {
	sets, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	for plies, set := range sets {
		if len(set) == 0 {
			t.Errorf("no mate in %d problems are bundled", plies)
		}
		for i, p := range set {
			t.Run(fmt.Sprintf("mate%d/%d", plies, i), func(t *testing.T) {
				t.Parallel()
				line, ok := tsume.UniqueSolution(p.Position, plies)
				if !ok || len(line) != len(p.Solution) {
					t.Fatalf("%s is not a unique mate in %d", p.Position.SFEN(), plies)
				}
				for j := range line {
					if line[j] != p.Solution[j] {
						t.Fatalf("%s: solution differs at move %d", p.Position.SFEN(), j+1)
					}
				}
			})
		}
	}
}
