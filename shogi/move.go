package shogi

import "fmt"

type Move struct {
	From    int
	To      int
	Drop    Kind
	Promote bool
}

func (m Move) IsDrop() bool { return m.Drop != None }

func squareUSI(sq int) string {
	x, y := XY(sq)
	return fmt.Sprintf("%d%c", 9-x, 'a'+y)
}

func (m Move) USI() string {
	if m.IsDrop() {
		return kindLetter(m.Drop) + "*" + squareUSI(m.To)
	}
	s := squareUSI(m.From) + squareUSI(m.To)
	if m.Promote {
		s += "+"
	}
	return s
}

type dir struct{ dx, dy int }

var (
	goldDirs   = []dir{{-1, -1}, {0, -1}, {1, -1}, {-1, 0}, {1, 0}, {0, 1}}
	silverDirs = []dir{{-1, -1}, {0, -1}, {1, -1}, {-1, 1}, {1, 1}}
	kingDirs   = []dir{{-1, -1}, {0, -1}, {1, -1}, {-1, 0}, {1, 0}, {-1, 1}, {0, 1}, {1, 1}}
	diagDirs   = []dir{{-1, -1}, {1, -1}, {-1, 1}, {1, 1}}
	orthoDirs  = []dir{{0, -1}, {-1, 0}, {1, 0}, {0, 1}}
)

// moveDirs returns step and slide directions from Black's point of view.
func moveDirs(p Piece) (steps, slides []dir) {
	if p.Promoted {
		switch p.Kind {
		case Bishop:
			return orthoDirs, diagDirs
		case Rook:
			return diagDirs, orthoDirs
		default:
			return goldDirs, nil
		}
	}
	switch p.Kind {
	case Pawn:
		return []dir{{0, -1}}, nil
	case Lance:
		return nil, []dir{{0, -1}}
	case Knight:
		return []dir{{-1, -2}, {1, -2}}, nil
	case Silver:
		return silverDirs, nil
	case Gold:
		return goldDirs, nil
	case Bishop:
		return nil, diagDirs
	case Rook:
		return nil, orthoDirs
	case King:
		return kingDirs, nil
	}
	return nil, nil
}

func forward(c Color, d dir) dir {
	if c == White {
		return dir{d.dx, -d.dy}
	}
	return d
}

// relativeRank is 0 on the mover's far rank.
func relativeRank(c Color, y int) int {
	if c == White {
		return 8 - y
	}
	return y
}

func mustPromote(p Piece, y int) bool {
	r := relativeRank(p.Color, y)
	switch p.Kind {
	case Pawn, Lance:
		return r == 0
	case Knight:
		return r <= 1
	}
	return false
}

func (pos *Position) attacks(from, to int) bool {
	p := pos.Board[from]
	fx, fy := XY(from)
	tx, ty := XY(to)
	steps, slides := moveDirs(p)
	for _, d := range steps {
		d = forward(p.Color, d)
		if fx+d.dx == tx && fy+d.dy == ty {
			return true
		}
	}
	for _, d := range slides {
		d = forward(p.Color, d)
		x, y := fx+d.dx, fy+d.dy
		for onBoard(x, y) {
			if x == tx && y == ty {
				return true
			}
			if !pos.Board[Square(x, y)].Empty() {
				break
			}
			x, y = x+d.dx, y+d.dy
		}
	}
	return false
}

var knightOffsets = []dir{{-1, -2}, {1, -2}, {-1, 2}, {1, 2}}

// Attacked only looks at the neighbours, knight squares, and the first piece on each ray, since
// no other square can hold an attacker.
func (pos *Position) Attacked(sq int, by Color) bool {
	x0, y0 := XY(sq)
	candidate := func(x, y int) bool {
		from := Square(x, y)
		p := pos.Board[from]
		return p.Color == by && pos.attacks(from, sq)
	}
	for _, d := range knightOffsets {
		x, y := x0+d.dx, y0+d.dy
		if onBoard(x, y) && !pos.Board[Square(x, y)].Empty() && candidate(x, y) {
			return true
		}
	}
	for _, d := range kingDirs {
		x, y := x0+d.dx, y0+d.dy
		for onBoard(x, y) {
			if !pos.Board[Square(x, y)].Empty() {
				if candidate(x, y) {
					return true
				}
				break
			}
			x, y = x+d.dx, y+d.dy
		}
	}
	return false
}

func (pos *Position) InCheck(c Color) bool {
	k := pos.KingSquare(c)
	return k >= 0 && pos.Attacked(k, c.Opp())
}

func (pos *Position) Apply(m Move) Position {
	next := *pos
	c := pos.Turn
	if m.IsDrop() {
		next.Hand[c][m.Drop]--
		next.Board[m.To] = Piece{Kind: m.Drop, Color: c}
	} else {
		p := next.Board[m.From]
		if captured := next.Board[m.To]; !captured.Empty() {
			next.Hand[c][captured.Kind]++
		}
		if m.Promote {
			p.Promoted = true
		}
		next.Board[m.To] = p
		next.Board[m.From] = Piece{}
	}
	next.Turn = c.Opp()
	return next
}

func (pos *Position) pseudoMoves() []Move {
	c := pos.Turn
	var moves []Move
	add := func(from, to int, p Piece) {
		_, fy := XY(from)
		_, ty := XY(to)
		promotable := p.Kind.CanPromote() && !p.Promoted &&
			(relativeRank(c, fy) <= 2 || relativeRank(c, ty) <= 2)
		if promotable {
			moves = append(moves, Move{From: from, To: to, Promote: true})
		}
		if !mustPromote(p, ty) {
			moves = append(moves, Move{From: from, To: to})
		}
	}
	for from, p := range pos.Board {
		if p.Empty() || p.Color != c {
			continue
		}
		fx, fy := XY(from)
		steps, slides := moveDirs(p)
		for _, d := range steps {
			d = forward(c, d)
			x, y := fx+d.dx, fy+d.dy
			if !onBoard(x, y) {
				continue
			}
			if t := pos.Board[Square(x, y)]; t.Empty() || t.Color != c {
				add(from, Square(x, y), p)
			}
		}
		for _, d := range slides {
			d = forward(c, d)
			x, y := fx+d.dx, fy+d.dy
			for onBoard(x, y) {
				t := pos.Board[Square(x, y)]
				if !t.Empty() && t.Color == c {
					break
				}
				add(from, Square(x, y), p)
				if !t.Empty() {
					break
				}
				x, y = x+d.dx, y+d.dy
			}
		}
	}
	for _, k := range HandKinds {
		if pos.Hand[c][k] == 0 {
			continue
		}
		for to := 0; to < 81; to++ {
			if !pos.Board[to].Empty() {
				continue
			}
			x, y := XY(to)
			if mustPromote(Piece{Kind: k, Color: c}, y) {
				continue
			}
			if k == Pawn && pos.hasPawnOnFile(c, x) {
				continue
			}
			moves = append(moves, Move{From: -1, To: to, Drop: k})
		}
	}
	return moves
}

// Valid reports whether no piece is stuck on a rank it can never leave and no file has two pawns.
func (pos *Position) Valid() bool {
	for sq, p := range pos.Board {
		_, y := XY(sq)
		if !p.Empty() && !p.Promoted && mustPromote(p, y) {
			return false
		}
	}
	for _, c := range []Color{Black, White} {
		for x := 0; x < 9; x++ {
			pawns := 0
			for y := 0; y < 9; y++ {
				p := pos.Board[Square(x, y)]
				if p.Kind == Pawn && p.Color == c && !p.Promoted {
					pawns++
				}
			}
			if pawns > 1 {
				return false
			}
		}
	}
	return true
}

func (pos *Position) hasPawnOnFile(c Color, x int) bool {
	for y := 0; y < 9; y++ {
		p := pos.Board[Square(x, y)]
		if p.Kind == Pawn && p.Color == c && !p.Promoted {
			return true
		}
	}
	return false
}

// LegalMoves excludes moves that leave the mover's king in check and pawn-drop mates.
func (pos *Position) LegalMoves() []Move {
	return pos.legalMoves(true)
}

func (pos *Position) legalMoves(checkPawnDropMate bool) []Move {
	c := pos.Turn
	var legal []Move
	for _, m := range pos.pseudoMoves() {
		next := pos.Apply(m)
		if next.InCheck(c) {
			continue
		}
		if checkPawnDropMate && m.Drop == Pawn && next.InCheck(c.Opp()) && len(next.legalMoves(false)) == 0 {
			continue
		}
		legal = append(legal, m)
	}
	return legal
}

func (pos *Position) Checks() []Move {
	var checks []Move
	for _, m := range pos.LegalMoves() {
		next := pos.Apply(m)
		if next.InCheck(pos.Turn.Opp()) {
			checks = append(checks, m)
		}
	}
	return checks
}

func parseSquare(s string) (int, error) {
	if len(s) != 2 || s[0] < '1' || s[0] > '9' || s[1] < 'a' || s[1] > 'i' {
		return 0, fmt.Errorf("bad square %q", s)
	}
	return Square(9-int(s[0]-'0'), int(s[1]-'a')), nil
}

func ParseUSI(s string) (Move, error) {
	if len(s) == 4 && s[1] == '*' {
		k, ok := sfenKinds[rune(s[0])]
		if !ok || k == King {
			return Move{}, fmt.Errorf("bad drop %q", s)
		}
		to, err := parseSquare(s[2:])
		return Move{From: -1, To: to, Drop: k}, err
	}
	if len(s) != 4 && !(len(s) == 5 && s[4] == '+') {
		return Move{}, fmt.Errorf("bad move %q", s)
	}
	from, err := parseSquare(s[:2])
	if err != nil {
		return Move{}, err
	}
	to, err := parseSquare(s[2:4])
	return Move{From: from, To: to, Promote: len(s) == 5}, err
}
