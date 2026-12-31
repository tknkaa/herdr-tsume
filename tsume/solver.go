package tsume

import "github.com/tknkaa/herdr-tsume/shogi"

// Black is always the attacker and must check on every move.

func mates(pos *shogi.Position, plies int) bool {
	if plies < 1 {
		return false
	}
	for _, m := range pos.Checks() {
		next := pos.Apply(m)
		if !escapes(&next, plies-1) {
			return true
		}
	}
	return false
}

func escapes(pos *shogi.Position, plies int) bool {
	moves := pos.LegalMoves()
	if len(moves) == 0 {
		return false
	}
	if plies == 0 {
		return true
	}
	for _, m := range moves {
		next := pos.Apply(m)
		if !mates(&next, plies-1) {
			return true
		}
	}
	return false
}

// MateLength returns the shortest mate length up to maxPlies, or 0 when there is none.
func MateLength(pos *shogi.Position, maxPlies int) int {
	for n := 1; n <= maxPlies; n += 2 {
		if mates(pos, n) {
			return n
		}
	}
	return 0
}

func matingMoves(pos *shogi.Position, plies int) []shogi.Move {
	var winning []shogi.Move
	for _, m := range pos.Checks() {
		next := pos.Apply(m)
		if !escapes(&next, plies-1) {
			winning = append(winning, m)
		}
	}
	return winning
}

// UniqueSolution returns the main line of a mate in exactly plies moves when every attacker move
// along it is forced, the defender never drops a piece, and Black ends with an empty hand.
func UniqueSolution(pos shogi.Position, plies int) ([]shogi.Move, bool) {
	if MateLength(&pos, plies) != plies {
		return nil, false
	}
	var line []shogi.Move
	for remaining := plies; ; remaining -= 2 {
		winning := matingMoves(&pos, remaining)
		if len(winning) != 1 {
			return nil, false
		}
		line = append(line, winning[0])
		pos = pos.Apply(winning[0])
		if remaining == 1 {
			break
		}
		defense, ok := longestDefense(&pos, remaining-1)
		if !ok || defense.IsDrop() {
			return nil, false
		}
		line = append(line, defense)
		pos = pos.Apply(defense)
	}
	for _, n := range pos.Hand[shogi.Black] {
		if n > 0 {
			return nil, false
		}
	}
	return line, true
}

func longestDefense(pos *shogi.Position, plies int) (shogi.Move, bool) {
	var best shogi.Move
	bestLen := -1
	for _, m := range pos.LegalMoves() {
		next := pos.Apply(m)
		n := MateLength(&next, plies-1)
		if n == 0 {
			return m, false
		}
		if n > bestLen {
			best, bestLen = m, n
		}
	}
	return best, bestLen == plies-1
}
