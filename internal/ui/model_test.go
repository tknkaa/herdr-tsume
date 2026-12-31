package ui

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"charm.land/lipgloss/v2"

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
	m := New(func(int) (tsume.Problem, bool) { return p, true }, Japanese)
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
	if m.loading || m.solved || m.step != 0 || m.status != statusSolvedNext {
		t.Errorf("next problem not shown: loading=%v solved=%v step=%d status=%d", m.loading, m.solved, m.step, m.status)
	}
}

func TestWrongCheckIsRejected(t *testing.T) {
	m := start(t, problem(t, headGold, "G*5b"))
	m = at(press(t, m, "1"), "4b")
	m = press(t, m, "enter")
	if m.step != 0 || m.status != statusWrong {
		t.Errorf("step=%d status=%d", m.step, m.status)
	}
	if m.pos != m.problem.Position {
		t.Error("a wrong move must not change the board")
	}
}

func TestNonCheckIsRejected(t *testing.T) {
	m := start(t, problem(t, headGold, "G*5b"))
	m = at(press(t, m, "1"), "1i")
	m = press(t, m, "enter")
	if m.step != 0 || m.status != statusNotCheck {
		t.Errorf("step=%d status=%d", m.step, m.status)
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
	if declined.loading || declined.selection != nil || declined.status != statusNotCheck {
		t.Errorf("n must decline promotion, not load the next problem: loading=%v status=%d", declined.loading, declined.status)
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
		t.Errorf("Japanese: got %q, want %q", got, want)
	}
	m = press(t, m, "L")
	if got, want := m.answer(), "1.R*7a 2.K8a-8b 3.R7d-7c+"; got != want {
		t.Errorf("English: got %q, want %q", got, want)
	}
}

func TestEnglishMarksCapturesAndDeclinedPromotion(t *testing.T) {
	for _, tc := range []struct{ usi, want string }{
		{"5e5c+", "R5ex5c+"},
		{"5e5c", "R5ex5c="},
		{"5e5d", "R5e-5d"},
		{"G*5b", "G*5b"},
	} {
		m := start(t, problem(t, "4k4/9/4p4/9/4R4/9/9/9/9 b G 1", tc.usi))
		m.lang = English
		if got := m.answer(); got != "1."+tc.want {
			t.Errorf("%s: got %q, want %q", tc.usi, got, "1."+tc.want)
		}
	}
}

func TestLanguageFromEnvironment(t *testing.T) {
	for _, tc := range []struct {
		env  map[string]string
		want Lang
	}{
		{map[string]string{}, English},
		{map[string]string{"LANG": "ja_JP.UTF-8"}, Japanese},
		{map[string]string{"LANG": "en_US.UTF-8"}, English},
		{map[string]string{"LC_MESSAGES": "ja_JP.UTF-8", "LANG": "en_US.UTF-8"}, Japanese},
		{map[string]string{"LC_ALL": "C", "LANG": "ja_JP.UTF-8"}, English},
	} {
		if got := LangFromEnv(func(k string) string { return tc.env[k] }); got != tc.want {
			t.Errorf("%v: got %d, want %d", tc.env, got, tc.want)
		}
	}
}

func TestParseLang(t *testing.T) {
	if l, err := ParseLang("ja"); err != nil || l != Japanese {
		t.Errorf("ja: %d %v", l, err)
	}
	if l, err := ParseLang("en"); err != nil || l != English {
		t.Errorf("en: %d %v", l, err)
	}
	if _, err := ParseLang("fr"); err == nil {
		t.Error("fr must be rejected")
	}
}

func TestToggleLanguage(t *testing.T) {
	m := start(t, problem(t, headGold, "G*5b"))
	if !strings.Contains(m.View().Content, "1手詰") {
		t.Fatal("Japanese view expected")
	}
	m = press(t, m, "L")
	if view := m.View().Content; !strings.Contains(view, "Mate in 1") || strings.Contains(view, "1手詰") {
		t.Errorf("L must switch to English:\n%s", view)
	}
	if press(t, m, "L").lang != Japanese {
		t.Error("L must switch back to Japanese")
	}
}

func TestViewFitsThePopup(t *testing.T) {
	m := start(t, problem(t, "1k7/s8/9/2R6/9/9/9/9/9 b R 1", "R*7a", "8a8b", "7d7c+"))
	m = press(t, m, "a", "1")
	for _, lang := range []Lang{Japanese, English} {
		m.lang = lang
		for s := range statusCount {
			m.status = s
			for _, loading := range []bool{false, true} {
				m.loading = loading
				view := m.View().Content
				if w, h := lipgloss.Width(view), lipgloss.Height(view); w > frameWidth || h > frameHeight {
					t.Errorf("lang=%d status=%d loading=%v: %dx%d exceeds %dx%d\n%s", lang, s, loading, w, h, frameWidth, frameHeight, view)
				}
			}
		}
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

func TestBoardRowsLineUp(t *testing.T) {
	m := start(t, problem(t, "1k7/s8/9/2R6/9/9/9/9/9 b R 1", "R*7a", "8a8b", "7d7c+"))
	for _, lang := range []Lang{Japanese, English} {
		rows := strings.Split(m.board(catalogs[lang]), "\n")
		for i, row := range rows {
			if lipgloss.Width(row) != lipgloss.Width(rows[0]) {
				t.Errorf("lang=%d row %d is %d wide, row 0 is %d", lang, i, lipgloss.Width(row), lipgloss.Width(rows[0]))
			}
		}
	}
}

func marked(m Model) []string {
	var squares []string
	for sq, ok := range m.destinations() {
		if ok {
			x, y := shogi.XY(sq)
			squares = append(squares, fmt.Sprintf("%d%c", 9-x, 'a'+y))
		}
	}
	return squares
}

func TestSelectedPieceMarksItsLegalDestinations(t *testing.T) {
	m := start(t, problem(t, "1k7/s8/9/2R6/9/9/9/9/9 b R 1", "R*7a", "8a8b", "7d7c+"))
	if got := marked(m); len(got) != 0 {
		t.Errorf("nothing selected, but marked %v", got)
	}
	m = press(t, at(m, "7d"), "enter")
	want := []string{"7a", "7b", "7c", "9d", "8d", "6d", "5d", "4d", "3d", "2d", "1d", "7e", "7f", "7g", "7h", "7i"}
	if got := marked(m); !sameSet(got, want) {
		t.Errorf("rook on 7d: got %v, want %v", got, want)
	}
	if got := marked(press(t, m, "esc")); len(got) != 0 {
		t.Errorf("esc must clear the marks, got %v", got)
	}
}

func TestSelectedHandPieceMarksEmptySquares(t *testing.T) {
	m := press(t, start(t, problem(t, headGold, "G*5b")), "1")
	got := marked(m)
	if len(got) != 79 || slices.Contains(got, "5a") || slices.Contains(got, "5c") {
		t.Errorf("gold drop must mark the 79 empty squares, got %d: %v", len(got), got)
	}
}

func sameSet(a, b []string) bool {
	a, b = slices.Clone(a), slices.Clone(b)
	slices.Sort(a)
	slices.Sort(b)
	return slices.Equal(a, b)
}
