package ui

import (
	"fmt"
	"strings"

	"github.com/tknkaa/herdr-tsume/internal/shogi"
)

type Lang int

const (
	Japanese Lang = iota
	English
)

func ParseLang(s string) (Lang, error) {
	switch s {
	case "ja":
		return Japanese, nil
	case "en":
		return English, nil
	}
	return 0, fmt.Errorf("unknown language %q, want ja or en", s)
}

// LangFromEnv follows the POSIX precedence: the first set of LC_ALL, LC_MESSAGES and LANG decides.
func LangFromEnv(getenv func(string) string) Lang {
	for _, key := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		if v := getenv(key); v != "" {
			if strings.HasPrefix(v, "ja") {
				return Japanese
			}
			return English
		}
	}
	return English
}

type status int

const (
	statusNone status = iota
	statusCorrect
	statusSolved
	statusSolvedNext
	statusWrong
	statusNotCheck
	statusIllegal
	statusPromote
	statusGenFailed
	statusCount
)

type keyHelp struct{ key, desc string }

type catalog struct {
	loading     func(plies int) string
	title       func(plies int) string
	progress    func(move, plies int) string
	whiteHand   string
	blackHand   string
	handEmpty   string
	answer      string
	files       [9]string
	ranks       [9]string
	status      [statusCount]string
	help        [][]keyHelp
	loadingHelp []keyHelp
	answerMove  func(ply int, move string) string
	notation    func(c catalog, pos *shogi.Position, mv shogi.Move) string
}

func (c catalog) square(sq int) string {
	x, y := shogi.XY(sq)
	return c.files[x] + c.ranks[y]
}

var catalogs = [...]catalog{
	Japanese: {
		loading:   func(plies int) string { return fmt.Sprintf("%d手詰の問題を用意しています…", plies) },
		title:     func(plies int) string { return fmt.Sprintf("%d手詰", plies) },
		progress:  func(move, plies int) string { return fmt.Sprintf("%d/%d手目", move, plies) },
		whiteHand: "後手の持ち駒  残り全部",
		blackHand: "先手の持ち駒",
		handEmpty: "なし",
		answer:    "答え",
		files:     [9]string{"９", "８", "７", "６", "５", "４", "３", "２", "１"},
		ranks:     [9]string{"一", "二", "三", "四", "五", "六", "七", "八", "九"},
		status: [statusCount]string{
			statusCorrect:    "正解。",
			statusSolved:     "正解！",
			statusSolvedNext: "正解！ 次の問題です。",
			statusWrong:      "不正解です。もう一度考えてみましょう。",
			statusNotCheck:   "王手ではありません。詰将棋では毎手王手をかけます。",
			statusIllegal:    "そこには指せません。",
			statusPromote:    "成りますか？ (y/n)",
			statusGenFailed:  "問題を作れませんでした。n でもう一度試せます。",
		},
		help: [][]keyHelp{
			{{"hjkl/矢印", "移動"}, {"Enter", "選ぶ・指す"}, {"1-7", "持ち駒"}, {"Esc", "取消"}},
			{{"r", "やり直し"}, {"a", "答え"}, {"n", "次"}, {"m", "手数"}, {"L", "English"}, {"q", "終了"}},
		},
		loadingHelp: []keyHelp{{"m", "手数"}, {"L", "English"}, {"q", "終了"}},
		answerMove: func(ply int, move string) string {
			return [2]string{"▲", "△"}[ply%2] + move
		},
		notation: func(c catalog, pos *shogi.Position, mv shogi.Move) string {
			if mv.IsDrop() {
				return c.square(mv.To) + mv.Drop.Kanji() + "打"
			}
			s := c.square(mv.To) + pos.Board[mv.From].Kanji()
			if mv.Promote {
				s += "成"
			}
			return s
		},
	},
	English: {
		loading:   func(plies int) string { return fmt.Sprintf("Preparing a mate-in-%d problem…", plies) },
		title:     func(plies int) string { return fmt.Sprintf("Mate in %d", plies) },
		progress:  func(move, plies int) string { return fmt.Sprintf("Move %d/%d", move, plies) },
		whiteHand: "White holds all remaining pieces",
		blackHand: "In hand",
		handEmpty: "none",
		answer:    "Answer",
		files:     [9]string{"9", "8", "7", "6", "5", "4", "3", "2", "1"},
		ranks:     [9]string{"a", "b", "c", "d", "e", "f", "g", "h", "i"},
		status: [statusCount]string{
			statusCorrect:    "Correct.",
			statusSolved:     "Solved!",
			statusSolvedNext: "Solved! Here is the next problem.",
			statusWrong:      "Not the answer. Try again.",
			statusNotCheck:   "Not a check. Every move in tsume must give check.",
			statusIllegal:    "That piece cannot go there.",
			statusPromote:    "Promote? (y/n)",
			statusGenFailed:  "Could not make a problem. Press n to try again.",
		},
		help: [][]keyHelp{
			{{"hjkl/arrows", "move"}, {"Enter", "select/play"}, {"1-7", "hand"}, {"Esc", "cancel"}},
			{{"r", "reset"}, {"a", "answer"}, {"n", "next"}, {"m", "length"}, {"L", "日本語"}, {"q", "quit"}},
		},
		loadingHelp: []keyHelp{{"m", "length"}, {"L", "日本語"}, {"q", "quit"}},
		answerMove: func(ply int, move string) string {
			return fmt.Sprintf("%d.%s", ply+1, move)
		},
		notation: func(c catalog, pos *shogi.Position, mv shogi.Move) string {
			if mv.IsDrop() {
				return mv.Drop.Letter() + "*" + c.square(mv.To)
			}
			p := pos.Board[mv.From]
			s := p.Kind.Letter()
			if p.Promoted {
				s = "+" + s
			}
			s += c.square(mv.From)
			if pos.Board[mv.To].Empty() {
				s += "-"
			} else {
				s += "x"
			}
			s += c.square(mv.To)
			switch {
			case mv.Promote:
				s += "+"
			case couldPromote(pos, mv):
				s += "="
			}
			return s
		},
	},
}

func couldPromote(pos *shogi.Position, mv shogi.Move) bool {
	promoted := mv
	promoted.Promote = true
	for _, legal := range pos.LegalMoves() {
		if legal == promoted {
			return true
		}
	}
	return false
}
