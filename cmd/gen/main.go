package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"math/rand/v2"
	"os"
	"time"

	"github.com/tknkaa/herdr-tsume/internal/tsume"
)

type record struct {
	SFEN     string   `json:"sfen"`
	Moves    int      `json:"moves"`
	Solution []string `json:"solution"`
}

func main() {
	plies := flag.Int("n", 3, "mate length in plies")
	count := flag.Int("count", 1, "number of problems")
	timeout := flag.Duration("timeout", 30*time.Second, "time limit per problem")
	asJSON := flag.Bool("json", false, "print one JSON object per line")
	seed := flag.Uint64("seed", uint64(time.Now().UnixNano()), "random seed")
	flag.Parse()

	rng := rand.New(rand.NewPCG(*seed, 0))
	enc := json.NewEncoder(os.Stdout)
	for range *count {
		ctx, cancel := context.WithTimeout(context.Background(), *timeout)
		start := time.Now()
		p, ok := tsume.Generate(ctx, rng, *plies)
		cancel()
		if !ok {
			fmt.Fprintln(os.Stderr, "timeout")
			continue
		}
		r := record{SFEN: p.Position.SFEN(), Moves: *plies}
		for _, m := range p.Solution {
			r.Solution = append(r.Solution, m.USI())
		}
		if *asJSON {
			if err := enc.Encode(r); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			continue
		}
		fmt.Print(p.Position.String())
		fmt.Println(r.SFEN)
		fmt.Println(r.Solution)
		fmt.Printf("%v\n\n", time.Since(start).Round(time.Millisecond))
	}
}
