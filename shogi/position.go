package shogi

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"
)

type Color int8

const (
	Black Color = 0
	White Color = 1
)

func (c Color) Opp() Color { return 1 - c }

type Kind int8

const (
	None Kind = iota
	Pawn
	Lance
	Knight
	Silver
	Gold
	Bishop
	Rook
	King
)

var HandKinds = []Kind{Rook, Bishop, Gold, Silver, Knight, Lance, Pawn}

var TotalPieces = map[Kind]int{Pawn: 18, Lance: 4, Knight: 4, Silver: 4, Gold: 4, Bishop: 2, Rook: 2}

func (k Kind) CanPromote() bool {
	return k != None && k != Gold && k != King
}

type Piece struct {
	Kind     Kind
	Color    Color
	Promoted bool
}

func (p Piece) Empty() bool { return p.Kind == None }

// Squares are indexed y*9+x, where x=0 is file 9 and y=0 is rank 1 (Black's far side).
type Position struct {
	Board [81]Piece
	Hand  [2][8]int
	Turn  Color
}

func Square(x, y int) int { return y*9 + x }

func XY(sq int) (int, int) { return sq % 9, sq / 9 }

func onBoard(x, y int) bool { return x >= 0 && x < 9 && y >= 0 && y < 9 }

var sfenKinds = map[rune]Kind{'P': Pawn, 'L': Lance, 'N': Knight, 'S': Silver, 'G': Gold, 'B': Bishop, 'R': Rook, 'K': King}

func kindLetter(k Kind) string { return string("_PLNSGBRK"[k]) }

func ParseSFEN(s string) (Position, error) {
	var pos Position
	fields := strings.Fields(s)
	if len(fields) < 3 {
		return pos, fmt.Errorf("sfen needs board, turn and hand: %q", s)
	}
	rows := strings.Split(fields[0], "/")
	if len(rows) != 9 {
		return pos, fmt.Errorf("sfen board needs 9 ranks: %q", fields[0])
	}
	for y, row := range rows {
		x := 0
		promoted := false
		for _, r := range row {
			switch {
			case r == '+':
				promoted = true
			case unicode.IsDigit(r):
				x += int(r - '0')
			default:
				k, ok := sfenKinds[unicode.ToUpper(r)]
				if !ok || x >= 9 {
					return pos, fmt.Errorf("bad sfen rank %q", row)
				}
				c := Black
				if unicode.IsLower(r) {
					c = White
				}
				pos.Board[Square(x, y)] = Piece{Kind: k, Color: c, Promoted: promoted}
				promoted = false
				x++
			}
		}
		if x != 9 {
			return pos, fmt.Errorf("sfen rank %q does not have 9 files", row)
		}
	}
	switch fields[1] {
	case "b":
		pos.Turn = Black
	case "w":
		pos.Turn = White
	default:
		return pos, fmt.Errorf("bad sfen turn %q", fields[1])
	}
	if fields[2] != "-" {
		n := 0
		for _, r := range fields[2] {
			if unicode.IsDigit(r) {
				n = n*10 + int(r-'0')
				continue
			}
			k, ok := sfenKinds[unicode.ToUpper(r)]
			if !ok || k == King {
				return pos, fmt.Errorf("bad sfen hand %q", fields[2])
			}
			c := Black
			if unicode.IsLower(r) {
				c = White
			}
			if n == 0 {
				n = 1
			}
			pos.Hand[c][k] += n
			n = 0
		}
	}
	return pos, nil
}

func (pos *Position) SFEN() string {
	var b strings.Builder
	for y := 0; y < 9; y++ {
		if y > 0 {
			b.WriteByte('/')
		}
		empty := 0
		for x := 0; x < 9; x++ {
			p := pos.Board[Square(x, y)]
			if p.Empty() {
				empty++
				continue
			}
			if empty > 0 {
				b.WriteString(strconv.Itoa(empty))
				empty = 0
			}
			if p.Promoted {
				b.WriteByte('+')
			}
			l := kindLetter(p.Kind)
			if p.Color == White {
				l = strings.ToLower(l)
			}
			b.WriteString(l)
		}
		if empty > 0 {
			b.WriteString(strconv.Itoa(empty))
		}
	}
	if pos.Turn == Black {
		b.WriteString(" b ")
	} else {
		b.WriteString(" w ")
	}
	hand := ""
	for _, c := range []Color{Black, White} {
		for _, k := range HandKinds {
			n := pos.Hand[c][k]
			if n == 0 {
				continue
			}
			if n > 1 {
				hand += strconv.Itoa(n)
			}
			l := kindLetter(k)
			if c == White {
				l = strings.ToLower(l)
			}
			hand += l
		}
	}
	if hand == "" {
		hand = "-"
	}
	b.WriteString(hand)
	b.WriteString(" 1")
	return b.String()
}

// GiveRestToWhite puts every piece that is not on the board or in Black's hand into White's hand,
// following the tsume shogi convention.
func (pos *Position) GiveRestToWhite() {
	used := map[Kind]int{}
	for _, p := range pos.Board {
		if !p.Empty() && p.Kind != King {
			used[p.Kind]++
		}
	}
	for k, total := range TotalPieces {
		pos.Hand[White][k] = total - used[k] - pos.Hand[Black][k]
	}
}

func (pos *Position) KingSquare(c Color) int {
	for sq, p := range pos.Board {
		if p.Kind == King && p.Color == c {
			return sq
		}
	}
	return -1
}
