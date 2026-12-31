package ui

import (
	"strings"
	"testing"

	"github.com/tknkaa/herdr-tsume/internal/shogi"
	"github.com/tknkaa/herdr-tsume/internal/tsume"
)

func problem(t *testing.T, sfen string, solution ...string) tsume.Problem {
	t.Helper()
	pos, err := shogi.ParseSFEN(sfen)
	if err != nil {
		t.Fatal(err)
	}
	pos.GiveRestToWhite()
	p := tsume.Problem{Position: pos}
	for _, s := range solution {
		m, err := shogi.ParseUSI(s)
		if err != nil {
			t.Fatal(err)
		}
		p.Solution = append(p.Solution, m)
	}
	return p
}

func start(t *testing.T, p tsume.Problem) Model {
	t.Helper()
	m := New(func(int) (tsume.Problem, bool) { return p, true })
	updated, _ := m.Update(problemMsg{p, true})
	return updated.(Model)
}

func press(t *testing.T, m Model, keys ...string) Model {
	t.Helper()
	for _, k := range keys {
		updated, _ := m.key(k)
		m = updated.(Model)
	}
	return m
}

func at(m Model, square string) Model {
	m.cx = 9 - int(square[0]-'0')
	m.cy = int(square[1] - 'a')
	return m
}

const headGold = "4k4/9/4P4/9/9/9/9/9/9 b G 1"

func TestSolvingLoadsTheNextProblem(t *testing.T) {
	m := start(t, problem(t, headGold, "G*5b"))
	m = press(t, m, "1")
	m = at(m, "5b")
	updated, cmd := m.key("enter")
	m = updated.(Model)
	if !m.solved || !m.loading || cmd == nil {
		t.Fatalf("solved=%v loading=%v cmd=%v", m.solved, m.loading, cmd != nil)
	}
	updated, _ = m.Update(cmd())
	m = updated.(Model)
	if m.loading || m.solved || m.step != 0 || !strings.Contains(m.message, "正解") {
		t.Errorf("next problem not shown: loading=%v solved=%v step=%d message=%q", m.loading, m.solved, m.step, m.message)
	}
}

func TestWrongCheckIsRejected(t *testing.T) {
	m := start(t, problem(t, headGold, "G*5b"))
	m = at(press(t, m, "1"), "4b")
	m = press(t, m, "enter")
	if m.step != 0 || !strings.Contains(m.message, "不正解") {
		t.Errorf("step=%d message=%q", m.step, m.message)
	}
	if m.pos != m.problem.Position {
		t.Error("a wrong move must not change the board")
	}
}

func TestNonCheckIsRejected(t *testing.T) {
	m := start(t, problem(t, headGold, "G*5b"))
	m = at(press(t, m, "1"), "1i")
	m = press(t, m, "enter")
	if m.step != 0 || !strings.Contains(m.message, "王手ではありません") {
		t.Errorf("step=%d message=%q", m.step, m.message)
	}
}

func TestDefenderRepliesImmediately(t *testing.T) {
	m := start(t, problem(t, "1k7/s8/9/2R6/9/9/9/9/9 b R 1", "R*7a", "8a8b", "7d7c+"))
	m = at(press(t, m, "1"), "7a")
	m = press(t, m, "enter")
	if m.step != 2 || m.pos.Turn != shogi.Black {
		t.Fatalf("step=%d turn=%d", m.step, m.pos.Turn)
	}
}

func TestPromotionPrompt(t *testing.T) {
	m := start(t, problem(t, "1k7/s8/9/2R6/9/9/9/9/9 b R 1", "R*7a", "8a8b", "7d7c+"))
	m = press(t, at(press(t, m, "1"), "7a"), "enter")
	m = press(t, at(m, "7d"), "enter")
	m = press(t, at(m, "7c"), "enter")
	if _, ok := m.selection.(promotionChoice); !ok {
		t.Fatal("no promotion prompt")
	}

	declined := press(t, m, "n")
	if declined.loading || declined.selection != nil || !strings.Contains(declined.message, "王手ではありません") {
		t.Errorf("n must decline promotion, not load the next problem: loading=%v message=%q", declined.loading, declined.message)
	}

	updated, _ := m.key("y")
	if !updated.(Model).solved {
		t.Error("promoting solves the problem")
	}
}

func TestEscapeCancelsSelection(t *testing.T) {
	m := start(t, problem(t, headGold, "G*5b"))
	m = press(t, m, "1", "esc")
	if m.selection != nil {
		t.Errorf("selection=%v", m.selection)
	}
}

func TestResetRestoresTheStart(t *testing.T) {
	m := start(t, problem(t, "1k7/s8/9/2R6/9/9/9/9/9 b R 1", "R*7a", "8a8b", "7d7c+"))
	m = press(t, at(press(t, m, "1"), "7a"), "enter")
	m = press(t, m, "r")
	if m.step != 0 || m.pos != m.problem.Position {
		t.Errorf("step=%d", m.step)
	}
}

func TestAnswerNotation(t *testing.T) {
	m := start(t, problem(t, "1k7/s8/9/2R6/9/9/9/9/9 b R 1", "R*7a", "8a8b", "7d7c+"))
	if got, want := m.answer(), "▲７一飛打 △８二玉 ▲７三飛成"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestCursorStaysOnBoard(t *testing.T) {
	m := start(t, problem(t, headGold, "G*5b"))
	m = press(t, m, strings.Split(strings.Repeat("h", 12)+strings.Repeat("k", 12), "")...)
	if m.cx != 0 || m.cy != 0 {
		t.Errorf("cursor at %d,%d", m.cx, m.cy)
	}
	m = press(t, m, strings.Split(strings.Repeat("l", 12)+strings.Repeat("j", 12), "")...)
	if m.cx != 8 || m.cy != 8 {
		t.Errorf("cursor at %d,%d", m.cx, m.cy)
	}
}
