package problems

import (
	"bufio"
	"bytes"
	"embed"
	"encoding/json"
	"fmt"

	"github.com/tknkaa/herdr-tsume/internal/shogi"
	"github.com/tknkaa/herdr-tsume/internal/tsume"
)

//go:embed *.jsonl
var files embed.FS

type record struct {
	SFEN     string   `json:"sfen"`
	Solution []string `json:"solution"`
}

// Load returns the bundled problems for each mate length.
func Load() (map[int][]tsume.Problem, error) {
	sets := map[int][]tsume.Problem{}
	for _, plies := range []int{1, 3, 5} {
		data, err := files.ReadFile(fmt.Sprintf("mate%d.jsonl", plies))
		if err != nil {
			return nil, err
		}
		sc := bufio.NewScanner(bytes.NewReader(data))
		for sc.Scan() {
			var r record
			if err := json.Unmarshal(sc.Bytes(), &r); err != nil {
				return nil, err
			}
			pos, err := shogi.ParseSFEN(r.SFEN)
			if err != nil {
				return nil, err
			}
			p := tsume.Problem{Position: pos}
			for _, s := range r.Solution {
				mv, err := shogi.ParseUSI(s)
				if err != nil {
					return nil, err
				}
				p.Solution = append(p.Solution, mv)
			}
			sets[plies] = append(sets[plies], p)
		}
	}
	return sets, nil
}
