package tsume

import (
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

func TestHeadGoldMate(t *testing.T) {
	pos := mustParse(t, "4k4/9/4P4/9/9/9/9/9/9 b G 1")
	line, ok := UniqueSolution(pos, 1)
	if !ok || len(line) != 1 || line[0].USI() != "G*5b" {
		t.Fatalf("want G*5b, got %v ok=%v", line, ok)
	}
}

func TestPawnDropMateIsIllegal(t *testing.T) {
	pos := mustParse(t, "8k/6G2/9/7N1/9/9/9/9/9 b P 1")
	for _, m := range pos.LegalMoves() {
		if m.USI() == "P*1b" {
			t.Fatal("pawn drop mate must be illegal")
		}
	}
	if MateLength(&pos, 1) != 0 {
		t.Fatal("there is no mate in 1")
	}
}

func TestSFENRoundTrip(t *testing.T) {
	const sfen = "l+R5nk/6g2/4ppsp1/8p/9/9/9/9/9 b BGS2p 1"
	pos, err := shogi.ParseSFEN(sfen)
	if err != nil {
		t.Fatal(err)
	}
	if got := pos.SFEN(); got != sfen {
		t.Fatalf("got %q", got)
	}
}
