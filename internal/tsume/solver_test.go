package tsume

import (
	"context"
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/tknkaa/herdr-tsume/internal/shogi"
)

func mustParse(t *testing.T, sfen string) shogi.Position {
	t.Helper()
	pos, err := shogi.ParseSFEN(sfen)
	if err != nil {
		t.Fatal(err)
	}
	pos.GiveRestToWhite()
	return pos
}

func usi(moves []shogi.Move) []string {
	var s []string
	for _, m := range moves {
		s = append(s, m.USI())
	}
	return s
}

func TestUniqueSolution(t *testing.T) {
	tests := []struct {
		name  string
		sfen  string
		plies int
		want  []string
	}{
		{"head gold mate in 1", "4k4/9/4P4/9/9/9/9/9/9 b G 1", 1, []string{"G*5b"}},
		{"mate in 3 ending with a promotion", "1k7/s8/9/2R6/9/9/9/9/9 b R 1", 3, []string{"R*7a", "8a8b", "7d7c+"}},
		{"mate in 3 with two drops", "7bp/6G1k/9/9/9/9/9/9/9 b RG 1", 3, []string{"R*2b", "1b1c", "G*2d"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			line, ok := UniqueSolution(mustParse(t, tt.sfen), tt.plies)
			if !ok || !slices.Equal(usi(line), tt.want) {
				t.Errorf("got %v ok=%v, want %v", usi(line), ok, tt.want)
			}
		})
	}
}

func TestUniqueSolutionRejects(t *testing.T) {
	tests := []struct {
		name  string
		sfen  string
		plies int
	}{
		{"two mating moves", "k8/9/1S7/9/9/9/9/9/9 b G 1", 1},
		{"pieces left in hand", "4k4/9/4P4/9/9/9/9/9/9 b GP 1", 1},
		{"shorter mate exists", "4k4/9/4P4/9/9/9/9/9/9 b G 1", 3},
		{"no mate", "4k4/9/9/9/9/9/9/9/9 b G 1", 3},
		{"mate in 1 when useless interpositions do not count", "1g7/k8/9/9/1R7/9/9/9/9 b RG 1", 5},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if line, ok := UniqueSolution(mustParse(t, tt.sfen), tt.plies); ok {
				t.Errorf("accepted %v", usi(line))
			}
		})
	}
}

func TestMateLength(t *testing.T) {
	tests := []struct {
		sfen string
		want int
	}{
		{"4k4/9/4P4/9/9/9/9/9/9 b G 1", 1},
		{"1k7/s8/9/2R6/9/9/9/9/9 b R 1", 3},
		{"4k4/9/9/9/9/9/9/9/9 b G 1", 0},
		{"8k/6G2/9/7N1/9/9/9/9/9 b P 1", 0},
	}
	for _, tt := range tests {
		pos := mustParse(t, tt.sfen)
		if got := MateLength(&pos, 3); got != tt.want {
			t.Errorf("%s: got %d, want %d", tt.sfen, got, tt.want)
		}
	}
}

func TestGenerate(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 1))
	for _, plies := range []int{1, 3} {
		p, ok := Generate(context.Background(), rng, plies)
		if !ok {
			t.Fatalf("no mate in %d", plies)
		}
		line, ok := UniqueSolution(p.Position, plies)
		if !ok || !slices.Equal(usi(line), usi(p.Solution)) {
			t.Errorf("generated %s does not have the unique solution %v", p.Position.SFEN(), usi(p.Solution))
		}
		if p.Position.Turn != shogi.Black || p.Position.InCheck(shogi.White) || !p.Position.Valid() {
			t.Errorf("generated %s is not a proper starting position", p.Position.SFEN())
		}
	}
}

func TestGenerateStopsWhenCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, ok := Generate(ctx, rand.New(rand.NewPCG(1, 1)), 5); ok {
		t.Error("returned a problem after cancel")
	}
}
