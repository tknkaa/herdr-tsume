package shogi

import (
	"math/rand/v2"
	"testing"
)

func TestAttackedMatchesFullScan(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	kinds := []Kind{Pawn, Lance, Knight, Silver, Gold, Bishop, Rook, King}
	for range 2000 {
		var pos Position
		for range 12 {
			pos.Board[rng.IntN(81)] = Piece{Kind: kinds[rng.IntN(len(kinds))], Color: Color(rng.IntN(2)), Promoted: rng.IntN(3) == 0}
		}
		for sq := range 81 {
			for _, by := range []Color{Black, White} {
				want := false
				for from, p := range pos.Board {
					if !p.Empty() && p.Color == by && pos.attacks(from, sq) {
						want = true
					}
				}
				if got := pos.Attacked(sq, by); got != want {
					t.Fatalf("%s sq=%d by=%d got %v", pos.SFEN(), sq, by, got)
				}
			}
		}
	}
}
