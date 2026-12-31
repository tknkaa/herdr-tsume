package shogi

import "testing"

func TestSFENRoundTrip(t *testing.T) {
	for _, sfen := range []string{
		startSFEN,
		"l+R5nk/6g2/4ppsp1/8p/9/9/9/9/9 b BGS2p 1",
		"4k4/9/9/9/9/9/9/9/9 w 18P2r 1",
	} {
		pos := mustParse(t, sfen)
		if got := pos.SFEN(); got != sfen {
			t.Errorf("got %q, want %q", got, sfen)
		}
	}
}

func TestParseSFENErrors(t *testing.T) {
	for _, sfen := range []string{
		"",
		"9/9/9/9/9/9/9/9 b - 1",
		"10/9/9/9/9/9/9/9/9 b - 1",
		"8/9/9/9/9/9/9/9/9 b - 1",
		"X8/9/9/9/9/9/9/9/9 b - 1",
		"9/9/9/9/9/9/9/9/9 x - 1",
		"9/9/9/9/9/9/9/9/9 b K 1",
	} {
		if _, err := ParseSFEN(sfen); err == nil {
			t.Errorf("%q must be rejected", sfen)
		}
	}
}

func TestGiveRestToWhite(t *testing.T) {
	pos := mustParse(t, "4k4/9/4P4/9/9/9/9/9/9 b G 1")
	pos.GiveRestToWhite()
	want := map[Kind]int{Pawn: 17, Lance: 4, Knight: 4, Silver: 4, Gold: 3, Bishop: 2, Rook: 2}
	for k, n := range want {
		if pos.Hand[White][k] != n {
			t.Errorf("White holds %d of kind %d, want %d", pos.Hand[White][k], k, n)
		}
	}
}
