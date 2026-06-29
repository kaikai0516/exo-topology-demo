package server

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"exo-topology-demo/internal/cluster"
	"exo-topology-demo/internal/model"
	"exo-topology-demo/internal/webui"
)

const maxHeartbeatBytes = 1 << 20

type Config struct {
	BaseURL   string
	AssetsDir string
}

type handler struct {
	store    *cluster.Store
	config   Config
	fallback http.Handler
}

func New(store *cluster.Store, config Config) http.Handler {
	if store == nil {
		store = cluster.NewStore(time.Now)
	}
	config.BaseURL = strings.TrimRight(config.BaseURL, "/")
	return &handler{store: store, config: config, fallback: webui.Handler()}
}

func (h *handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch {
	case r.URL.Path == "/healthz":
		if !requireMethod(w, r, http.MethodGet) {
			return
		}
		w.WriteHeader(http.StatusOK)
	case r.URL.Path == "/api/topology":
		if !requireMethod(w, r, http.MethodGet) {
			return
		}
		writeJSON(w, h.store.Snapshot())
	case r.URL.Path == "/api/heartbeat":
		if !requireMethod(w, r, http.MethodPost) {
			return
		}
		h.heartbeat(w, r)
	case r.URL.Path == "/api/events":
		if !requireMethod(w, r, http.MethodGet) {
			return
		}
		h.events(w, r)
	case r.URL.Path == "/join.sh":
		if !requireMethod(w, r, http.MethodGet) {
			return
		}
		w.Header().Set("Content-Type", "text/x-shellscript; charset=utf-8")
		_, _ = w.Write([]byte(Installer(h.config.BaseURL)))
	case strings.HasPrefix(r.URL.Path, "/downloads/"):
		if !requireMethod(w, r, http.MethodGet) {
			return
		}
		h.download(w, r)
	default:
		if !requireMethod(w, r, http.MethodGet) {
			return
		}
		h.fallback.ServeHTTP(w, r)
	}
}

func (h *handler) heartbeat(w http.ResponseWriter, r *http.Request) {
	body := http.MaxBytesReader(w, r.Body, maxHeartbeatBytes)
	defer body.Close()

	var node model.Node
	decoder := json.NewDecoder(body)
	if err := decoder.Decode(&node); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			http.Error(w, "heartbeat body exceeds 1 MiB", http.StatusRequestEntityTooLarge)
			return
		}
		http.Error(w, "invalid heartbeat JSON", http.StatusBadRequest)
		return
	}
	if node.ID == "" {
		http.Error(w, "node id is required", http.StatusBadRequest)
		return
	}
	var extra any
	if err := decoder.Decode(&extra); err == nil {
		http.Error(w, "heartbeat must contain one JSON object", http.StatusBadRequest)
		return
	}
	h.store.Heartbeat(node)
	w.WriteHeader(http.StatusNoContent)
}

func (h *handler) events(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	updates, unsubscribe := h.store.Subscribe()
	defer unsubscribe()
	if !sendSnapshot(w, flusher, h.store.Snapshot()) {
		return
	}

	keepalive := time.NewTicker(10 * time.Second)
	defer keepalive.Stop()
	for {
		select {
		case snapshot := <-updates:
			if !sendSnapshot(w, flusher, snapshot) {
				return
			}
		case <-keepalive.C:
			if _, err := fmt.Fprint(w, ": keepalive\n\n"); err != nil {
				return
			}
			flusher.Flush()
		case <-r.Context().Done():
			return
		}
	}
}

func sendSnapshot(w http.ResponseWriter, flusher http.Flusher, snapshot model.Topology) bool {
	data, err := json.Marshal(snapshot)
	if err != nil {
		return false
	}
	if _, err := fmt.Fprintf(w, "data: %s\n\n", data); err != nil {
		return false
	}
	flusher.Flush()
	return true
}

func (h *handler) download(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimPrefix(r.URL.Path, "/downloads/")
	if name != "agent-linux-amd64" && name != "agent-linux-arm64" {
		http.NotFound(w, r)
		return
	}
	for _, candidate := range []string{name, "demo-" + name} {
		file := filepath.Join(h.config.AssetsDir, candidate)
		info, err := os.Stat(file)
		if err != nil || !info.Mode().IsRegular() {
			continue
		}
		http.ServeFile(w, r, file)
		return
	}
	http.NotFound(w, r)
}

func requireMethod(w http.ResponseWriter, r *http.Request, method string) bool {
	if r.Method == method {
		return true
	}
	w.Header().Set("Allow", method)
	http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	return false
}

func writeJSON(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(value)
}
