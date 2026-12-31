package problems

import (
	"testing"

	"github.com/tknkaa/herdr-tsume/internal/tsume"
)

func TestBundledProblemsAreUnique(t *testing.T) {
	sets, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	for plies, set := range sets {
		for _, p := range set {
			line, ok := tsume.UniqueSolution(p.Position, plies)
			if !ok || len(line) != len(p.Solution) {
				t.Fatalf("%s is not a unique mate in %d", p.Position.SFEN(), plies)
			}
			for i := range line {
				if line[i] != p.Solution[i] {
					t.Fatalf("%s: solution differs at move %d", p.Position.SFEN(), i+1)
				}
			}
		}
	}
}
