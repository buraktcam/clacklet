//go:build !windows

package main

import (
	"flag"
	"fmt"
	"math/rand"
	"os"
	"time"
)

// Non-Windows builds exist for development only: they serve the pages and,
// with -demo, press random keys so the overlay can be checked in a browser.
func runPlatform(app *App) {
	demo := flag.Bool("demo", false, "rastgele tuş basışları üret")
	flag.Parse()

	l, err := app.Listen()
	if err != nil {
		fmt.Fprintln(os.Stderr, "port açılamadı:", err)
		os.Exit(1)
	}
	fmt.Fprintln(os.Stderr, "ayarlar:", app.SettingsURL(), " overlay:", app.OverlayURL())
	if *demo {
		go func() {
			for {
				ids := app.keys.TrackedIDs()
				if len(ids) == 0 {
					time.Sleep(500 * time.Millisecond)
					continue
				}
				id := ids[rand.Intn(len(ids))]
				app.keys.Set(id, true, time.Now())
				time.Sleep(time.Duration(150+rand.Intn(350)) * time.Millisecond)
				app.keys.Set(id, false, time.Now())
				time.Sleep(time.Duration(50+rand.Intn(200)) * time.Millisecond)
			}
		}()
	}
	if err := app.Serve(l); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// Labels come from the catalog as-is outside Windows.
func layoutLabel(k *CatalogKey) string { return "" }
