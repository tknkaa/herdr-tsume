package ui

import (
	"context"
	"fmt"
	"math/rand/v2"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/tknkaa/herdr-tsume/internal/shogi"
	"github.com/tknkaa/herdr-tsume/internal/tsume"
)

// Source returns a problem for the given mate length, or false when it has none ready.
type Source func(plies int) (tsume.Problem, bool)

var lengths = []int{1, 3, 5}

type Model struct {
	source    Source
	rng       *rand.Rand
	lengthIdx int

	problem   tsume.Problem
	pos       shogi.Position
	step      int
	loading   bool
	solved    bool
	showMoves bool

	cx, cy    int
	selection selection
	lastTo    int
	message   string
}

type selection interface{ isSelection() }

type pieceSelected struct{ from int }

type handSelected struct{ kind shogi.Kind }

type promotionChoice struct{ promote, decline shogi.Move }

func (pieceSelected) isSelection()   {}
func (handSelected) isSelection()    {}
func (promotionChoice) isSelection() {}

func (s pieceSelected) allows(mv shogi.Move) bool { return !mv.IsDrop() && mv.From == s.from }

func (s handSelected) allows(mv shogi.Move) bool { return mv.Drop == s.kind }

type problemMsg struct {
	problem tsume.Problem
	ok      bool
}

func New(source Source) Model {
	return Model{source: source, rng: rand.New(rand.NewPCG(uint64(time.Now().UnixNano()), 0)), lastTo: -1, cx: 4, cy: 1}
}

func (m Model) plies() int { return lengths[m.lengthIdx] }

func (m Model) Init() tea.Cmd { return m.load() }

func (m *Model) load() tea.Cmd {
	m.loading = true
	plies := m.plies()
	source, rng := m.source, m.rng
	return func() tea.Msg {
		if p, ok := source(plies); ok {
			return problemMsg{p, true}
		}
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		p, ok := tsume.Generate(ctx, rng, plies)
		return problemMsg{p, ok}
	}
}

func (m *Model) reset() {
	m.pos = m.problem.Position
	m.step = 0
	m.solved = false
	m.showMoves = false
	m.selection = nil
	m.lastTo = -1
	m.message = ""
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case problemMsg:
		m.loading = false
		if !msg.ok {
			m.message = "問題を作れませんでした。n でもう一度試せます。"
			return m, nil
		}
		m.problem = msg.problem
		solved := m.solved
		m.reset()
		if solved {
			m.message = "正解！ 次の問題です。"
		}
		return m, nil
	case tea.KeyPressMsg:
		return m.key(msg.String())
	}
	return m, nil
}

func (m Model) key(k string) (tea.Model, tea.Cmd) {
	if k == "q" || k == "ctrl+c" {
		return m, tea.Quit
	}
	if choice, ok := m.selection.(promotionChoice); ok {
		switch k {
		case "y":
			return m.try(choice.promote)
		case "n", "esc":
			return m.try(choice.decline)
		}
		return m, nil
	}
	switch k {
	case "n":
		return m, m.load()
	case "m":
		m.lengthIdx = (m.lengthIdx + 1) % len(lengths)
		return m, m.load()
	}
	if m.loading {
		return m, nil
	}
	switch k {
	case "left", "h":
		m.cx = max(m.cx-1, 0)
	case "right", "l":
		m.cx = min(m.cx+1, 8)
	case "up", "k":
		m.cy = max(m.cy-1, 0)
	case "down", "j":
		m.cy = min(m.cy+1, 8)
	case "esc":
		m.selection = nil
	case "r":
		m.reset()
	case "a":
		m.showMoves = true
	case "enter", "space":
		return m.selectSquare()
	default:
		if len(k) == 1 && k[0] >= '1' && k[0] <= '7' {
			m.selectHand(int(k[0] - '1'))
		}
	}
	return m, nil
}

func (m *Model) heldKinds() []shogi.Kind {
	var kinds []shogi.Kind
	for _, k := range shogi.HandKinds {
		if m.pos.Hand[shogi.Black][k] > 0 {
			kinds = append(kinds, k)
		}
	}
	return kinds
}

func (m *Model) selectHand(i int) {
	if m.solved || m.pos.Turn != shogi.Black {
		return
	}
	if kinds := m.heldKinds(); i < len(kinds) {
		m.selection = handSelected{kinds[i]}
	}
}

func (m Model) selectSquare() (tea.Model, tea.Cmd) {
	if m.solved || m.pos.Turn != shogi.Black {
		return m, nil
	}
	sq := shogi.Square(m.cx, m.cy)
	if p := m.pos.Board[sq]; !p.Empty() && p.Color == shogi.Black {
		m.selection = pieceSelected{sq}
		return m, nil
	}
	sel, ok := m.selection.(interface{ allows(shogi.Move) bool })
	if !ok {
		return m, nil
	}
	var candidates []shogi.Move
	for _, mv := range m.pos.LegalMoves() {
		if mv.To == sq && sel.allows(mv) {
			candidates = append(candidates, mv)
		}
	}
	switch len(candidates) {
	case 0:
		m.message = "そこには指せません。"
		return m, nil
	case 1:
		return m.try(candidates[0])
	default:
		if candidates[0].Promote {
			candidates[0], candidates[1] = candidates[1], candidates[0]
		}
		m.selection = promotionChoice{promote: candidates[1], decline: candidates[0]}
		m.message = "成りますか？ (y/n)"
		return m, nil
	}
}

func (m Model) try(mv shogi.Move) (tea.Model, tea.Cmd) {
	m.selection = nil
	next := m.pos.Apply(mv)
	if !next.InCheck(shogi.White) {
		m.message = "王手ではありません。詰将棋では毎手王手をかけます。"
		return m, nil
	}
	if mv.USI() != m.problem.Solution[m.step].USI() {
		m.message = "不正解です。もう一度考えてみましょう。"
		return m, nil
	}
	m.pos = next
	m.lastTo = mv.To
	m.step++
	if m.step == len(m.problem.Solution) {
		m.solved = true
		cmd := m.load()
		m.message = "正解！"
		return m, cmd
	}
	reply := m.problem.Solution[m.step]
	m.pos = m.pos.Apply(reply)
	m.lastTo = reply.To
	m.step++
	m.message = "正解。"
	return m, nil
}

var (
	cursorStyle   = lipgloss.NewStyle().Reverse(true)
	selectedStyle = lipgloss.NewStyle().Background(lipgloss.Color("3")).Foreground(lipgloss.Color("0"))
	lastMoveStyle = lipgloss.NewStyle().Underline(true).Bold(true)
	whiteStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("1"))
	dimStyle      = lipgloss.NewStyle().Faint(true)
)

func (m Model) View() tea.View {
	if m.loading {
		return tea.NewView(fmt.Sprintf("%d手詰の問題を用意しています…\n\nq: 終了", m.plies()))
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%d手詰  (%d/%d手目)\n\n", m.plies(), min(m.step+1, m.plies()), m.plies())
	b.WriteString("後手の持ち駒: 残り全部\n")
	b.WriteString("  ９ ８ ７ ６ ５ ４ ３ ２ １\n")
	for y := 0; y < 9; y++ {
		b.WriteString("|")
		for x := 0; x < 9; x++ {
			sq := shogi.Square(x, y)
			p := m.pos.Board[sq]
			cell := " ・"
			if !p.Empty() {
				if p.Color == shogi.White {
					cell = whiteStyle.Render("v" + p.Kanji())
				} else {
					cell = " " + p.Kanji()
				}
			}
			switch {
			case x == m.cx && y == m.cy:
				cell = cursorStyle.Render(cell)
			case m.selection == (pieceSelected{sq}):
				cell = selectedStyle.Render(cell)
			case sq == m.lastTo:
				cell = lastMoveStyle.Render(cell)
			}
			b.WriteString(cell)
		}
		b.WriteString("|" + shogi.RankKanji(y) + "\n")
	}
	b.WriteString("先手の持ち駒: ")
	kinds := m.heldKinds()
	if len(kinds) == 0 {
		b.WriteString("なし")
	}
	for i, k := range kinds {
		label := fmt.Sprintf("%d:%s", i+1, k.Kanji())
		if n := m.pos.Hand[shogi.Black][k]; n > 1 {
			label += fmt.Sprint(n)
		}
		if m.selection == (handSelected{k}) {
			label = selectedStyle.Render(label)
		}
		b.WriteString(label + " ")
	}
	b.WriteString("\n\n")
	if m.message != "" {
		b.WriteString(m.message + "\n")
	}
	if m.showMoves {
		b.WriteString("答え: " + m.answer() + "\n")
	}
	b.WriteString(dimStyle.Render("\n矢印/hjkl: 移動  Enter: 選ぶ・指す  1-7: 持ち駒  Esc: 取消\nr: やり直し  a: 答え  n: 次の問題  m: 手数を変える  q: 終了"))
	return tea.NewView(b.String())
}

func (m Model) answer() string {
	pos := m.problem.Position
	var parts []string
	for i, mv := range m.problem.Solution {
		mark := "▲"
		if i%2 == 1 {
			mark = "△"
		}
		parts = append(parts, mark+notation(&pos, mv))
		pos = pos.Apply(mv)
	}
	return strings.Join(parts, " ")
}

func notation(pos *shogi.Position, mv shogi.Move) string {
	x, y := shogi.XY(mv.To)
	dest := fmt.Sprintf("%c%s", []rune("９８７６５４３２１")[x], shogi.RankKanji(y))
	if mv.IsDrop() {
		return dest + mv.Drop.Kanji() + "打"
	}
	s := dest + pos.Board[mv.From].Kanji()
	if mv.Promote {
		s += "成"
	}
	return s
}
