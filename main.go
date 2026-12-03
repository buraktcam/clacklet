// Clacklet by buto: a small key overlay for streams.
// The exe listens only to the keys selected in the settings (nothing else
// leaves the process) and serves a transparent overlay page for OBS Browser
// Source on 127.0.0.1.
package main

var version = "1.2.0"

func newApp() *App {
	store := LoadConfig(configPath())
	hub := NewHub()
	keys := NewKeyState(func(down []string) {
		hub.Broadcast("keys", keysPayload{Down: down})
	})
	keys.SetTracked(store.Get().KeyIDs())
	return &App{store: store, hub: hub, keys: keys, port: store.Get().Port}
}

func main() {
	app := newApp()
	app.labels = CatalogWithLabels()
	runPlatform(app)
}
