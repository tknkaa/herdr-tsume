package tsume

import "github.com/tknkaa/herdr-tsume/internal/shogi"

// Black is always the attacker and must check on every move.

type key struct {
	pos   shogi.Position
	plies int
}

type solver struct {
	// Tsume convention treats a check that only a dropped interposition can answer as mate,
	// because such a drop is usually captured right away (muda-ai).
	dropOnlyIsMate bool
	mateMemo       map[key]bool
	escapeMemo     map[key]bool
}

func newSolver(dropOnlyIsMate bool) *solver {
	return &solver{dropOnlyIsMate: dropOnlyIsMate, mateMemo: map[key]bool{}, escapeMemo: map[key]bool{}}
}

func (s *solver) mates(pos *shogi.Position, plies int) bool {
	if plies < 1 {
		return false
	}
	k := key{*pos, plies}
	if v, ok := s.mateMemo[k]; ok {
		return v
	}
	result := false
	for _, m := range pos.Checks() {
		next := pos.Apply(m)
		if !s.escapes(&next, plies-1) {
			result = true
			break
		}
	}
	s.mateMemo[k] = result
	return result
}

func (s *solver) escapes(pos *shogi.Position, plies int) bool {
	k := key{*pos, plies}
	if v, ok := s.escapeMemo[k]; ok {
		return v
	}
	result := s.escapesUncached(pos, plies)
	s.escapeMemo[k] = result
	return result
}

func (s *solver) escapesUncached(pos *shogi.Position, plies int) bool {
	moves := pos.LegalMoves()
	if len(moves) == 0 || (s.dropOnlyIsMate && allDrops(moves)) {
		return false
	}
	if plies == 0 {
		return true
	}
	for _, m := range moves {
		next := pos.Apply(m)
		if !s.mates(&next, plies-1) {
			return true
		}
	}
	return false
}

func allDrops(moves []shogi.Move) bool {
	for _, m := range moves {
		if !m.IsDrop() {
			return false
		}
	}
	return true
}

func (s *solver) mateLength(pos *shogi.Position, maxPlies int) int {
	for n := 1; n <= maxPlies; n += 2 {
		if s.mates(pos, n) {
			return n
		}
	}
	return 0
}

// MateLength returns the shortest mate length up to maxPlies, or 0 when there is none.
func MateLength(pos *shogi.Position, maxPlies int) int {
	return newSolver(false).mateLength(pos, maxPlies)
}

func (s *solver) matingMoves(pos *shogi.Position, plies int) []shogi.Move {
	var winning []shogi.Move
	for _, m := range pos.Checks() {
		next := pos.Apply(m)
		if !s.escapes(&next, plies-1) {
			winning = append(winning, m)
		}
	}
	return winning
}

// UniqueSolution returns the main line of a mate in exactly plies moves when every attacker move
// along it is forced, the defender never drops a piece, and Black ends with an empty hand. The line
// must hold both under strict rules and when drop-only defenses count as mate, so a problem never
// has a shorter or different solution under the tsume convention.
func UniqueSolution(pos shogi.Position, plies int) ([]shogi.Move, bool) {
	strict, ok := newSolver(false).uniqueLine(pos, plies)
	if !ok {
		return nil, false
	}
	conventional, ok := newSolver(true).uniqueLine(pos, plies)
	if !ok || len(conventional) != len(strict) {
		return nil, false
	}
	for i := range strict {
		if strict[i] != conventional[i] {
			return nil, false
		}
	}
	return strict, true
}

func (s *solver) uniqueLine(pos shogi.Position, plies int) ([]shogi.Move, bool) {
	if s.mateLength(&pos, plies) != plies {
		return nil, false
	}
	var line []shogi.Move
	for remaining := plies; ; remaining -= 2 {
		winning := s.matingMoves(&pos, remaining)
		if len(winning) != 1 {
			return nil, false
		}
		line = append(line, winning[0])
		pos = pos.Apply(winning[0])
		if remaining == 1 {
			break
		}
		defense, ok := s.longestDefense(&pos, remaining-1)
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

func (s *solver) longestDefense(pos *shogi.Position, plies int) (shogi.Move, bool) {
	var best shogi.Move
	bestLen := -1
	for _, m := range pos.LegalMoves() {
		next := pos.Apply(m)
		n := s.mateLength(&next, plies-1)
		if n == 0 {
			return m, false
		}
		if n > bestLen {
			best, bestLen = m, n
		}
	}
	return best, bestLen == plies-1
}
