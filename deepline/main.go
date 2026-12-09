// DEEPLINE — a terminal fishing RPG.
package main

import (
	"flag"
	"fmt"
	"os"

	"deepline/game"
	"deepline/terminal"
)

func main() {
	savePath := flag.String("save", "", "path to the save file (default: user config dir)")
	flag.Parse()

	content, err := game.LoadContent()
	if err != nil {
		fmt.Fprintln(os.Stderr, "failed to load game data:", err)
		os.Exit(1)
	}
	path := *savePath
	if path == "" {
		path, err = game.DefaultSavePath()
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
	if err := terminal.Run(content, path); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
