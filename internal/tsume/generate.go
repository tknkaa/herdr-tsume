package tsume

import (
	"context"
	"math/rand/v2"

	"github.com/tknkaa/herdr-tsume/internal/shogi"
)

type Problem struct {
	Position shogi.Position
	Solution []shogi.Move
}

var boardKinds = []shogi.Kind{shogi.Pawn, shogi.Lance, shogi.Knight, shogi.Silver, shogi.Gold, shogi.Bishop, shogi.Rook}

// Generate searches random positions near a White king until one is a mate in exactly plies moves
// with a unique solution, or ctx is done.
func Generate(ctx context.Context, rng *rand.Rand, plies int) (Problem, bool) {
	for ctx.Err() == nil {
		pos, ok := randomPosition(rng)
		if !ok {
			continue
		}
		if line, ok := UniqueSolution(pos, plies); ok {
			return Problem{Position: pos, Solution: line}, true
		}
	}
	return Problem{}, false
}

func randomPosition(rng *rand.Rand) (shogi.Position, bool) {
	var pos shogi.Position
	kx, ky := rng.IntN(9), rng.IntN(3)
	pos.Board[shogi.Square(kx, ky)] = shogi.Piece{Kind: shogi.King, Color: shogi.White}

	place := func(c shogi.Color, radius int) {
		x := kx + rng.IntN(2*radius+1) - radius
		y := ky + rng.IntN(2*radius+1) - radius
		if x < 0 || x > 8 || y < 0 || y > 8 {
			return
		}
		sq := shogi.Square(x, y)
		if !pos.Board[sq].Empty() {
			return
		}
		k := boardKinds[rng.IntN(len(boardKinds))]
		p := shogi.Piece{Kind: k, Color: c, Promoted: k.CanPromote() && rng.IntN(4) == 0}
		pos.Board[sq] = p
	}
	for range rng.IntN(3) {
		place(shogi.White, 1)
	}
	for range 1 + rng.IntN(3) {
		place(shogi.Black, 3)
	}
	for range 1 + rng.IntN(2) {
		pos.Hand[shogi.Black][boardKinds[rng.IntN(len(boardKinds))]]++
	}
	pos.GiveRestToWhite()
	for _, n := range pos.Hand[shogi.White] {
		if n < 0 {
			return pos, false
		}
	}
	pos.Turn = shogi.Black
	return pos, pos.Valid() && !pos.InCheck(shogi.White)
}
