# herdr-tsume

Solve short tsume shogi (mate) problems in your terminal while your coding agents work.

Problems are generated on the fly: a solver picks random positions that mate in exactly N moves with a single solution.

Work in progress. The herdr plugin manifest is not there yet.

## Play

```sh
go run .
```

Move the cursor with the arrow keys or hjkl, press Enter to pick a piece and again to move it, and press 1-7 to pick a piece in hand. A solved problem is followed by the next one.

## Try the generator

```sh
go run ./cmd/gen -n 3 -count 2
```
