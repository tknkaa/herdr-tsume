# herdr-tsume

Solve short tsume shogi (mate) problems in your terminal while your coding agents work.

Problems are generated on the fly: a solver picks random positions that mate in exactly N moves with a single solution.

Work in progress. A TUI and the herdr plugin manifest are not there yet.

## Try the generator

```sh
go run ./cmd/gen -n 3 -count 2
```
