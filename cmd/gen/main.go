package main

import (
	"context"
	"flag"
	"fmt"
	"math/rand/v2"
	"os"
	"time"

	"github.com/tknkaa/herdr-tsume/tsume"
)

func main() {
	plies := flag.Int("n", 3, "mate length in plies")
	count := flag.Int("count", 1, "number of problems")
	timeout := flag.Duration("timeout", 30*time.Second, "time limit per problem")
	flag.Parse()

	rng := rand.New(rand.NewPCG(uint64(time.Now().UnixNano()), 0))
	for range *count {
		ctx, cancel := context.WithTimeout(context.Background(), *timeout)
		start := time.Now()
		p, ok := tsume.Generate(ctx, rng, *plies)
		cancel()
		if !ok {
			fmt.Fprintln(os.Stderr, "timeout")
			os.Exit(1)
		}
		fmt.Print(p.Position.String())
		fmt.Println(p.Position.SFEN())
		for _, m := range p.Solution {
			fmt.Print(m.USI(), " ")
		}
		fmt.Printf("\n%v\n\n", time.Since(start).Round(time.Millisecond))
	}
}
