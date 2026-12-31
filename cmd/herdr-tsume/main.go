package main

import (
	"flag"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/tknkaa/herdr-tsume/internal/problems"
	"github.com/tknkaa/herdr-tsume/internal/tsume"
	"github.com/tknkaa/herdr-tsume/internal/ui"
)

func main() {
	langFlag := flag.String("lang", "", "display language: ja or en (default from LANG)")
	flag.Parse()
	lang := ui.LangFromEnv(os.Getenv)
	langFile := ""
	if dir := os.Getenv("HERDR_PLUGIN_STATE_DIR"); dir != "" {
		langFile = filepath.Join(dir, "lang")
		if saved, err := os.ReadFile(langFile); err == nil {
			if l, err := ui.ParseLang(strings.TrimSpace(string(saved))); err == nil {
				lang = l
			}
		}
	}
	if *langFlag != "" {
		var err error
		if lang, err = ui.ParseLang(*langFlag); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
	}
	sets, err := problems.Load()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	bundled := func(plies int) (tsume.Problem, bool) {
		set := sets[plies]
		if len(set) == 0 {
			return tsume.Problem{}, false
		}
		return set[rand.IntN(len(set))], true
	}
	final, err := tea.NewProgram(ui.New(bundled, lang)).Run()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if langFile != "" {
		_ = os.WriteFile(langFile, []byte(final.(ui.Model).Lang().Code()+"\n"), 0o644)
	}
}
