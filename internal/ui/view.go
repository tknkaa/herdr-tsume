package ui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/tknkaa/herdr-tsume/internal/shogi"
)

const (
	frameWidth  = 62
	frameHeight = 24
	innerWidth  = frameWidth - 4
	innerHeight = frameHeight - 2
)

type tone int

const (
	neutral tone = iota
	good
	bad
)

var statusTone = [statusCount]tone{
	statusCorrect:    good,
	statusSolved:     good,
	statusSolvedNext: good,
	statusWrong:      bad,
	statusNotCheck:   bad,
	statusIllegal:    bad,
	statusGenFailed:  bad,
}

var (
	frameStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("8")).
			Padding(0, 1).
			Width(frameWidth).
			Height(frameHeight)
	titleStyle    = lipgloss.NewStyle().Bold(true)
	dimStyle      = lipgloss.NewStyle().Faint(true)
	keyStyle      = lipgloss.NewStyle().Bold(true)
	gridStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("8"))
	toneStyles    = [...]lipgloss.Style{neutral: lipgloss.NewStyle(), good: lipgloss.NewStyle().Foreground(lipgloss.Color("2")).Bold(true), bad: lipgloss.NewStyle().Foreground(lipgloss.Color("1")).Bold(true)}
	pickedStyle   = lipgloss.NewStyle().Background(lipgloss.Color("3")).Foreground(lipgloss.Color("0"))
	cursorStyle   = lipgloss.NewStyle().Reverse(true).Faint(false)
	lastMoveStyle = lipgloss.NewStyle().Underline(true).Bold(true)
	targetStyle   = lipgloss.NewStyle().Background(lipgloss.Color("4")).Faint(false)
	whiteStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("1"))
	emptyStyle    = lipgloss.NewStyle().Faint(true)
)

func (m Model) View() tea.View {
	c := catalogs[m.lang]
	var body string
	if m.loading {
		body = lipgloss.JoinVertical(lipgloss.Center,
			lipgloss.PlaceVertical(innerHeight-1, lipgloss.Center, c.loading(m.plies())),
			helpLine(c.loadingHelp))
	} else {
		body = m.game(c)
	}
	frame := frameStyle.Render(lipgloss.PlaceHorizontal(innerWidth, lipgloss.Center, body))
	if m.width > 0 && m.height > 0 {
		frame = lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, frame)
	}
	return tea.NewView(frame)
}

func (m Model) game(c catalog) string {
	title := titleStyle.Render(c.title(m.plies()))
	progress := dimStyle.Render(c.progress(min(m.step+1, m.plies()), m.plies()))
	header := title + strings.Repeat(" ", max(innerWidth-lipgloss.Width(title)-lipgloss.Width(progress), 1)) + progress

	lines := []string{
		header,
		"",
		dimStyle.Render(c.whiteHand),
		m.board(c),
		m.hand(c),
		"",
		toneStyles[statusTone[m.status]].Render(c.status[m.status]),
	}
	if m.showMoves {
		answer := dimStyle.Render(c.answer) + " " + m.answer()
		lines = append(lines, lipgloss.NewStyle().Width(innerWidth).Align(lipgloss.Center).Render(answer))
	}
	top := lipgloss.JoinVertical(lipgloss.Center, lines...)

	var help []string
	for _, line := range c.help {
		help = append(help, helpLine(line))
	}
	bottom := lipgloss.JoinVertical(lipgloss.Center, help...)
	return lipgloss.JoinVertical(lipgloss.Center,
		lipgloss.PlaceVertical(innerHeight-lipgloss.Height(bottom), lipgloss.Top, top),
		bottom)
}

func (m Model) board(c catalog) string {
	const pad = "   "
	targets := m.destinations()
	var b strings.Builder
	b.WriteString(pad + " ")
	for _, f := range c.files {
		b.WriteString(lipgloss.PlaceHorizontal(3, lipgloss.Left, " "+f))
	}
	b.WriteString(" " + pad + "\n")
	b.WriteString(pad + gridStyle.Render("┌"+strings.Repeat("─", 27)+"┐") + pad + "\n")
	for y := 0; y < 9; y++ {
		b.WriteString(pad + gridStyle.Render("│"))
		for x := 0; x < 9; x++ {
			sq := shogi.Square(x, y)
			b.WriteString(m.cell(sq, targets[sq]))
		}
		b.WriteString(gridStyle.Render("│") + " " + lipgloss.PlaceHorizontal(2, lipgloss.Left, c.ranks[y]) + "\n")
	}
	b.WriteString(pad + gridStyle.Render("└"+strings.Repeat("─", 27)+"┘") + pad)
	return b.String()
}

func (m Model) cell(sq int, target bool) string {
	p := m.pos.Board[sq]
	text := " ・"
	style := emptyStyle
	switch {
	case p.Empty():
	case p.Color == shogi.White:
		text = "v" + p.Kanji()
		style = whiteStyle
	default:
		style = lipgloss.NewStyle()
		text = " " + p.Kanji()
	}
	switch x, y := shogi.XY(sq); {
	case x == m.cx && y == m.cy:
		style = cursorStyle.Inherit(style)
	case m.selection == (pieceSelected{sq}):
		style = pickedStyle.Inherit(style)
	case target:
		style = targetStyle.Inherit(style)
	case sq == m.lastTo:
		style = lastMoveStyle.Inherit(style)
	}
	return style.Render(text)
}

func (m Model) hand(c catalog) string {
	parts := []string{dimStyle.Render(c.blackHand)}
	kinds := m.heldKinds()
	if len(kinds) == 0 {
		parts = append(parts, c.handEmpty)
	}
	for i, k := range kinds {
		label := fmt.Sprintf("%d %s", i+1, k.Kanji())
		if n := m.pos.Hand[shogi.Black][k]; n > 1 {
			label += fmt.Sprintf("×%d", n)
		}
		if m.selection == (handSelected{k}) {
			label = pickedStyle.Render(label)
		}
		parts = append(parts, label)
	}
	return strings.Join(parts, "  ")
}

func helpLine(keys []keyHelp) string {
	parts := make([]string, len(keys))
	for i, k := range keys {
		parts[i] = keyStyle.Render(k.key) + " " + dimStyle.Render(k.desc)
	}
	return strings.Join(parts, "  ")
}

func (m Model) answer() string {
	c := catalogs[m.lang]
	pos := m.problem.Position
	parts := make([]string, len(m.problem.Solution))
	for i, mv := range m.problem.Solution {
		parts[i] = c.answerMove(i, c.notation(c, &pos, mv))
		pos = pos.Apply(mv)
	}
	return strings.Join(parts, " ")
}
