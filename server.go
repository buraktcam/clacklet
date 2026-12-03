package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

//go:embed web
var webFS embed.FS

// Hub fans out server-sent events. Every message carries the full state, so
// a client that misses one message is corrected by the next.
type Hub struct {
	mu      sync.Mutex
	clients map[chan string]struct{}
}

func NewHub() *Hub { return &Hub{clients: map[chan string]struct{}{}} }

func (h *Hub) add() chan string {
	ch := make(chan string, 64)
	h.mu.Lock()
	h.clients[ch] = struct{}{}
	h.mu.Unlock()
	return ch
}

func (h *Hub) remove(ch chan string) {
	h.mu.Lock()
	delete(h.clients, ch)
	h.mu.Unlock()
}

func (h *Hub) Broadcast(event string, payload any) {
	msg := sseMessage(event, payload)
	h.mu.Lock()
	defer h.mu.Unlock()
	for ch := range h.clients {
		select {
		case ch <- msg:
		default: // slow client: skip, the next full-state message fixes it
		}
	}
}

func sseMessage(event string, payload any) string {
	data, _ := json.Marshal(payload)
	return "event: " + event + "\ndata: " + string(data) + "\n\n"
}

type keysPayload struct {
	Down []string `json:"down"`
}

type App struct {
	store  *ConfigStore
	hub    *Hub
	keys   *KeyState
	port   int
	labels []CatalogKey // catalog with layout-specific labels, resolved at start
}

func (a *App) BaseURL() string     { return fmt.Sprintf("http://127.0.0.1:%d", a.port) }
func (a *App) OverlayURL() string  { return a.BaseURL() + "/overlay" }
func (a *App) SettingsURL() string { return a.BaseURL() + "/" }

// Listen binds to loopback only, so nothing is reachable from the network.
func (a *App) Listen() (net.Listener, error) {
	return net.Listen("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(a.port)))
}

func (a *App) Serve(l net.Listener) error {
	sub, _ := fs.Sub(webFS, "web")
	mux := http.NewServeMux()
	page := func(name string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			data, err := fs.ReadFile(sub, name)
			if err != nil {
				http.NotFound(w, r)
				return
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Header().Set("Cache-Control", "no-store")
			w.Write(data)
		}
	}
	mux.HandleFunc("GET /{$}", page("settings.html"))
	mux.HandleFunc("GET /overlay", page("overlay.html"))
	mux.Handle("GET /assets/", http.StripPrefix("/assets/", http.FileServerFS(sub)))
	mux.HandleFunc("GET /events", a.handleEvents)
	mux.HandleFunc("GET /api/config", a.handleGetConfig)
	mux.HandleFunc("POST /api/config", a.handlePostConfig)
	mux.HandleFunc("GET /api/info", a.handleInfo)
	mux.HandleFunc("GET /api/keyboard", a.handleKeyboard)

	srv := &http.Server{Handler: a.guard(mux), ReadHeaderTimeout: 5 * time.Second}
	return srv.Serve(l)
}

// guard rejects requests whose Host is not our loopback address (blocks DNS
// rebinding) and cross-site writes.
func (a *App) guard(next http.Handler) http.Handler {
	p := strconv.Itoa(a.port)
	allowed := map[string]bool{"127.0.0.1:" + p: true, "localhost:" + p: true}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !allowed[strings.ToLower(r.Host)] {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		if r.Method != http.MethodGet {
			origin := r.Header.Get("Origin")
			if origin != "" && !allowed[strings.TrimPrefix(strings.ToLower(origin), "http://")] {
				http.Error(w, "forbidden", http.StatusForbidden)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

func (a *App) handleEvents(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Connection", "keep-alive")

	ch := a.hub.add()
	defer a.hub.remove(ch)

	io.WriteString(w, "retry: 1000\n\n")
	io.WriteString(w, sseMessage("config", a.store.Get()))
	io.WriteString(w, sseMessage("keys", keysPayload{Down: a.keys.Snapshot()}))
	flusher.Flush()

	ping := time.NewTicker(15 * time.Second)
	defer ping.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case msg := <-ch:
			if _, err := io.WriteString(w, msg); err != nil {
				return
			}
			flusher.Flush()
		case <-ping.C:
			if _, err := io.WriteString(w, ": ping\n\n"); err != nil {
				return
			}
			flusher.Flush()
		}
	}
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	json.NewEncoder(w).Encode(v)
}

func (a *App) handleGetConfig(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, a.store.Get())
}

func (a *App) handlePostConfig(w http.ResponseWriter, r *http.Request) {
	cfg := DefaultConfig()
	if err := json.NewDecoder(io.LimitReader(r.Body, 8192)).Decode(&cfg); err != nil {
		http.Error(w, "geçersiz ayar", http.StatusBadRequest)
		return
	}
	saved, err := a.store.Update(cfg)
	if err != nil {
		// Nothing changed: the overlay keeps the last saved settings.
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	a.keys.SetTracked(saved.KeyIDs())
	a.hub.Broadcast("config", saved)
	writeJSON(w, saved)
}

func (a *App) handleKeyboard(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, map[string]any{"keys": a.labels})
}

func (a *App) handleInfo(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, map[string]any{
		"version":     version,
		"overlayUrl":  a.OverlayURL(),
		"configPath":  a.store.path,
		"configError": a.store.LoadError(),
		"defaults":    DefaultConfig(),
	})
}
