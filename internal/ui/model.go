package ui

import (
	"context"
	"math/rand/v2"
	"time"

	tea "charm.land/bubbletea/v2"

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

	lang          Lang
	width, height int
	cx, cy        int
	selection     selection
	lastTo        int
	status        status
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

type moveFilter interface{ allows(shogi.Move) bool }

type problemMsg struct {
	problem tsume.Problem
	ok      bool
}

func New(source Source, lang Lang) Model {
	return Model{source: source, rng: rand.New(rand.NewPCG(uint64(time.Now().UnixNano()), 0)), lang: lang, loading: true, lastTo: -1, cx: 4, cy: 1}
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
	m.status = statusNone
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case problemMsg:
		m.loading = false
		if !msg.ok {
			m.status = statusGenFailed
			return m, nil
		}
		m.problem = msg.problem
		solved := m.solved
		m.reset()
		if solved {
			m.status = statusSolvedNext
		}
		return m, nil
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		return m, nil
	case tea.KeyPressMsg:
		return m.key(msg.String())
	}
	return m, nil
}

func (m Model) key(k string) (tea.Model, tea.Cmd) {
	switch k {
	case "q", "ctrl+c":
		return m, tea.Quit
	case "L":
		m.lang = (m.lang + 1) % Lang(len(catalogs))
		return m, nil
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
	if _, ok := m.selection.(moveFilter); !ok {
		return m, nil
	}
	var candidates []shogi.Move
	for _, mv := range m.selectedMoves() {
		if mv.To == sq {
			candidates = append(candidates, mv)
		}
	}
	switch len(candidates) {
	case 0:
		m.status = statusIllegal
		return m, nil
	case 1:
		return m.try(candidates[0])
	default:
		if candidates[0].Promote {
			candidates[0], candidates[1] = candidates[1], candidates[0]
		}
		m.selection = promotionChoice{promote: candidates[1], decline: candidates[0]}
		m.status = statusPromote
		return m, nil
	}
}

func (m Model) try(mv shogi.Move) (tea.Model, tea.Cmd) {
	m.selection = nil
	next := m.pos.Apply(mv)
	if !next.InCheck(shogi.White) {
		m.status = statusNotCheck
		return m, nil
	}
	if mv.USI() != m.problem.Solution[m.step].USI() {
		m.status = statusWrong
		return m, nil
	}
	m.pos = next
	m.lastTo = mv.To
	m.step++
	if m.step == len(m.problem.Solution) {
		m.solved = true
		cmd := m.load()
		m.status = statusSolved
		return m, cmd
	}
	reply := m.problem.Solution[m.step]
	m.pos = m.pos.Apply(reply)
	m.lastTo = reply.To
	m.step++
	m.status = statusCorrect
	return m, nil
}

func (m Model) selectedMoves() []shogi.Move {
	filter, ok := m.selection.(moveFilter)
	if !ok {
		return nil
	}
	var moves []shogi.Move
	for _, mv := range m.pos.LegalMoves() {
		if filter.allows(mv) {
			moves = append(moves, mv)
		}
	}
	return moves
}

func (m Model) destinations() [81]bool {
	var targets [81]bool
	for _, mv := range m.selectedMoves() {
		targets[mv.To] = true
	}
	return targets
}

func (m Model) Lang() Lang { return m.lang }
