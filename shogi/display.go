package shogi

import (
	"fmt"
	"strings"
)

var kanji = map[Kind]string{Pawn: "歩", Lance: "香", Knight: "桂", Silver: "銀", Gold: "金", Bishop: "角", Rook: "飛", King: "玉"}

var promotedKanji = map[Kind]string{Pawn: "と", Lance: "杏", Knight: "圭", Silver: "全", Bishop: "馬", Rook: "龍"}

var rankKanji = []string{"一", "二", "三", "四", "五", "六", "七", "八", "九"}

func (p Piece) Kanji() string {
	if p.Promoted {
		return promotedKanji[p.Kind]
	}
	return kanji[p.Kind]
}

func (k Kind) Kanji() string { return kanji[k] }

func RankKanji(y int) string { return rankKanji[y] }

func (pos *Position) HandString(c Color) string {
	var parts []string
	for _, k := range HandKinds {
		switch n := pos.Hand[c][k]; {
		case n == 1:
			parts = append(parts, kanji[k])
		case n > 1:
			parts = append(parts, fmt.Sprintf("%s%d", kanji[k], n))
		}
	}
	if len(parts) == 0 {
		return "なし"
	}
	return strings.Join(parts, " ")
}

func (pos *Position) String() string {
	var b strings.Builder
	b.WriteString("  ９ ８ ７ ６ ５ ４ ３ ２ １\n")
	for y := 0; y < 9; y++ {
		b.WriteString("|")
		for x := 0; x < 9; x++ {
			p := pos.Board[Square(x, y)]
			switch {
			case p.Empty():
				b.WriteString(" ・")
			case p.Color == White:
				b.WriteString("v" + p.Kanji())
			default:
				b.WriteString(" " + p.Kanji())
			}
		}
		b.WriteString("|" + rankKanji[y] + "\n")
	}
	b.WriteString("持ち駒: " + pos.HandString(Black) + "\n")
	return b.String()
}
