package shogi

import (
	"slices"
	"testing"
)

const startSFEN = "lnsgkgsnl/1r5b1/ppppppppp/9/9/9/PPPPPPPPP/1B5R1/LNSGKGSNL b - 1"

func mustParse(t *testing.T, sfen string) Position {
	t.Helper()
	pos, err := ParseSFEN(sfen)
	if err != nil {
		t.Fatal(err)
	}
	return pos
}

func perft(pos *Position, depth int) int {
	if depth == 0 {
		return 1
	}
	n := 0
	for _, m := range pos.LegalMoves() {
		next := pos.Apply(m)
		n += perft(&next, depth-1)
	}
	return n
}

func TestPerftFromStartPosition(t *testing.T) {
	pos := mustParse(t, startSFEN)
	for depth, want := range []int{1, 30, 900, 25470} {
		if got := perft(&pos, depth); got != want {
			t.Errorf("perft(%d) = %d, want %d", depth, got, want)
		}
	}
}

func usiMoves(moves []Move) []string {
	var s []string
	for _, m := range moves {
		s = append(s, m.USI())
	}
	slices.Sort(s)
	return s
}

func movesFrom(pos *Position, from string) []string {
	sq, err := parseSquare(from)
	if err != nil {
		panic(err)
	}
	var moves []Move
	for _, m := range pos.LegalMoves() {
		if !m.IsDrop() && m.From == sq {
			moves = append(moves, m)
		}
	}
	return usiMoves(moves)
}

func TestPromotion(t *testing.T) {
	tests := []struct {
		name, sfen, from string
		want             []string
	}{
		{"pawn entering the zone may promote", "4k4/9/9/4P4/9/9/9/9/9 b - 1", "5d", []string{"5d5c", "5d5c+"}},
		{"pawn on the last rank must promote", "k8/4P4/9/9/9/9/9/9/9 b - 1", "5b", []string{"5b5a+"}},
		{"knight on the last two ranks must promote", "k8/9/9/4N4/9/9/9/9/9 b - 1", "5d", []string{"5d4b+", "5d6b+"}},
		{"silver leaving the zone may promote", "k8/9/4S4/9/9/9/9/9/9 b - 1", "5c", []string{
			"5c4b", "5c4b+", "5c4d", "5c4d+", "5c5b", "5c5b+", "5c6b", "5c6b+", "5c6d", "5c6d+",
		}},
		{"gold never promotes", "k8/9/4G4/9/9/9/9/9/9 b - 1", "5c", []string{"5c4b", "5c4c", "5c5b", "5c5d", "5c6b", "5c6c"}},
		{"white pawn promotes on Black's side", "9/9/9/9/9/4p4/9/9/K8 w - 1", "5f", []string{"5f5g", "5f5g+"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pos := mustParse(t, tt.sfen)
			if got := movesFrom(&pos, tt.from); !slices.Equal(got, tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func dropSquares(pos *Position, k Kind) map[string]bool {
	squares := map[string]bool{}
	for _, m := range pos.LegalMoves() {
		if m.Drop == k {
			squares[squareUSI(m.To)] = true
		}
	}
	return squares
}

func TestDrops(t *testing.T) {
	pos := mustParse(t, "8k/9/9/9/4P4/9/9/9/K8 b PLN 1")
	pawn, lance, knight := dropSquares(&pos, Pawn), dropSquares(&pos, Lance), dropSquares(&pos, Knight)
	for _, sq := range []string{"5c", "5h"} {
		if pawn[sq] {
			t.Errorf("pawn drop on %s makes two pawns on a file", sq)
		}
	}
	if pawn["4a"] || lance["4a"] {
		t.Error("pawn and lance cannot be dropped on the last rank")
	}
	if knight["4a"] || knight["4b"] {
		t.Error("knight cannot be dropped on the last two ranks")
	}
	if !pawn["4b"] || !lance["4b"] || !knight["4c"] {
		t.Error("drops one rank further back must be allowed")
	}
	if pawn["5e"] || pawn["9i"] {
		t.Error("cannot drop on an occupied square")
	}
}

func TestPawnDropCheckThatIsNotMateIsLegal(t *testing.T) {
	pos := mustParse(t, "8k/9/9/9/9/9/9/9/9 b P 1")
	if !dropSquares(&pos, Pawn)["1b"] {
		t.Error("P*1b gives check but the king can escape, so it is legal")
	}
}

func TestPawnDropMateIsIllegal(t *testing.T) {
	pos := mustParse(t, "8k/6G2/9/7N1/9/9/9/9/9 b P 1")
	if dropSquares(&pos, Pawn)["1b"] {
		t.Error("P*1b mates, so it is illegal")
	}
}

func TestMovesThatLeaveTheKingInCheckAreIllegal(t *testing.T) {
	pos := mustParse(t, "4r4/9/9/9/9/9/9/4G4/4K4 b - 1")
	if got := movesFrom(&pos, "5h"); !slices.Equal(got, []string{"5h5g"}) {
		t.Errorf("pinned gold may only move along the pin, got %v", got)
	}
}

func TestApplyCapturesIntoHandUnpromoted(t *testing.T) {
	pos := mustParse(t, "k8/9/9/9/4+r4/4R4/9/9/9 b - 1")
	m, err := ParseUSI("5f5e")
	if err != nil {
		t.Fatal(err)
	}
	next := pos.Apply(m)
	if next.Hand[Black][Rook] != 1 || next.Turn != White {
		t.Errorf("got %s", next.SFEN())
	}
}

func TestParseUSI(t *testing.T) {
	for _, s := range []string{"7g7f", "8h2b+", "G*5b", "P*1i"} {
		m, err := ParseUSI(s)
		if err != nil {
			t.Fatal(err)
		}
		if m.USI() != s {
			t.Errorf("round trip of %s gave %s", s, m.USI())
		}
	}
	for _, s := range []string{"", "7g", "0a1b", "7g7j", "K*5b", "X*5b", "7g7f-"} {
		if _, err := ParseUSI(s); err == nil {
			t.Errorf("%q must be rejected", s)
		}
	}
}

func TestValid(t *testing.T) {
	tests := []struct {
		sfen string
		want bool
	}{
		{"4k4/9/9/9/9/9/9/9/9 b - 1", true},
		{"4P4/9/9/9/9/9/9/9/k8 b - 1", false},
		{"9/4N4/9/9/9/9/9/9/k8 b - 1", false},
		{"9/4+N4/9/9/9/9/9/9/k8 b - 1", true},
		{"k8/9/9/4P4/9/4P4/9/9/9 b - 1", false},
		{"k8/9/9/4P4/9/4+P4/9/9/9 b - 1", true},
	}
	for _, tt := range tests {
		pos := mustParse(t, tt.sfen)
		if got := pos.Valid(); got != tt.want {
			t.Errorf("%s: got %v, want %v", tt.sfen, got, tt.want)
		}
	}
}
