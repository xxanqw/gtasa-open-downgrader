package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"

	"github.com/ncruces/zenity"
	"github.com/xxanqw/gtasa-open-downgrader/internal/launcherapp"
	"github.com/xxanqw/gtasa-open-downgrader/internal/mtavalidation"
	"github.com/xxanqw/gtasa-open-downgrader/internal/platform"
	"github.com/xxanqw/gtasa-open-downgrader/internal/ui"
	"github.com/xxanqw/gtasa-open-downgrader/internal/updater"
)

func main() {
	if handled, err := mtavalidation.HelperMain(os.Args[1:]); handled {
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	if len(os.Args) == 5 && os.Args[1] == "--apply-update" {
		pid, e := strconv.Atoi(os.Args[2])
		if e == nil {
			e = updater.ApplyHelper(context.Background(), pid, os.Args[3], os.Args[4])
		}
		if e != nil {
			fmt.Fprintln(os.Stderr, e)
			os.Exit(1)
		}
		return
	}
	gamePath := flag.String("game", "", "game directory to scan")
	patchPath := flag.String("patches", "", "existing patch directory")
	version := flag.Bool("version", false, "print application version")
	var bottle string
	if runtime.GOOS == "darwin" {
		flag.StringVar(&bottle, "play-crossover", "", "launch --game in this CrossOver bottle after recovering multiplayer files")
	}
	flag.Parse()
	if *version {
		fmt.Println(updater.Version)
		return
	}
	if bottle != "" {
		if !filepath.IsAbs(*gamePath) || !filepath.IsAbs(bottle) || flag.NArg() != 0 {
			fmt.Fprintln(os.Stderr, "--play-crossover requires absolute game and bottle paths")
			os.Exit(2)
		}
		if err := platform.StartRGLGame(context.Background(), *gamePath, "", bottle, launcherapp.RecoverMultiplayer); err != nil {
			fmt.Fprintln(os.Stderr, err)
			_ = zenity.Error(err.Error(), zenity.Title("Could not start GTA San Andreas"))
			os.Exit(1)
		}
		return
	}
	ui.Run(*gamePath, *patchPath)
}
