# herdr-tsume

Solve short tsume shogi (mate) problems in your terminal while your coding agents work.

Problems are generated on the fly: a solver picks random positions that mate in exactly N moves with a single solution.

Work in progress.

## Install as a herdr plugin

Go is needed to build it.

```sh
herdr plugin install tknkaa/herdr-tsume
```

Open it from a key binding in herdr's `config.toml`:

```toml
[[keys.command]]
key = "prefix+t"
type = "plugin_action"
command = "tknkaa.tsume.play"
description = "tsume shogi"
```

Turn it off and on with `herdr plugin disable tknkaa.tsume` and `herdr plugin enable tknkaa.tsume`.

## Play without herdr

```sh
go run ./cmd/herdr-tsume
```

Move the cursor with the arrow keys or hjkl, press Enter to pick a piece and again to move it, and press 1-7 to pick a piece in hand. A solved problem is followed by the next one. Press m to change the mate length and L to switch between Japanese and English; herdr remembers the language. `--lang ja|en` overrides it.

## Try the generator

```sh
go run ./cmd/gen -n 3 -count 2
```
