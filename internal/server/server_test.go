package server

import (
	"bufio"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"exo-topology-demo/internal/cluster"
	"exo-topology-demo/internal/model"
)

func TestHeartbeatAndTopology(t *testing.T) {
	store := cluster.NewStore(time.Now)
	handler := New(store, Config{BaseURL: "http://center:1234"})

	req := httptest.NewRequest(http.MethodPost, "/api/heartbeat", strings.NewReader(`{"id":"n1","hostname":"gpu-01"}`))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("heartbeat status=%d body=%s", rec.Code, rec.Body.String())
	}

	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/topology", nil))
	var got model.Topology
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if len(got.Nodes) != 1 || got.Nodes[0].Hostname != "gpu-01" {
		t.Fatalf("unexpected topology: %#v", got)
	}
}

func TestHeartbeatRejectsInvalidAndOversizedBodies(t *testing.T) {
	handler := New(cluster.NewStore(time.Now), Config{})
	for _, tc := range []struct {
		name string
		body io.Reader
		code int
	}{
		{"invalid", strings.NewReader(`{"id":`), http.StatusBadRequest},
		{"missing id", strings.NewReader(`{"hostname":"x"}`), http.StatusBadRequest},
		{"oversized", strings.NewReader(`{"id":"x","hostname":"` + strings.Repeat("x", 1<<20) + `"}`), http.StatusRequestEntityTooLarge},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/heartbeat", tc.body))
			if rec.Code != tc.code {
				t.Fatalf("status=%d, want %d", rec.Code, tc.code)
			}
		})
	}
}

func TestSSEStartsWithSnapshotAndBroadcastsHeartbeat(t *testing.T) {
	store := cluster.NewStore(time.Now)
	ts := httptest.NewServer(New(store, Config{}))
	defer ts.Close()

	resp, err := http.Get(ts.URL + "/api/events")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	lines := make(chan string, 4)
	go func() {
		scanner := bufio.NewScanner(resp.Body)
		for scanner.Scan() {
			if strings.HasPrefix(scanner.Text(), "data: ") {
				lines <- scanner.Text()
			}
		}
	}()
	select {
	case <-lines:
	case <-time.After(time.Second):
		t.Fatal("missing initial SSE snapshot")
	}

	store.Heartbeat(model.Node{ID: "n1"})
	select {
	case line := <-lines:
		if !strings.Contains(line, `"id":"n1"`) {
			t.Fatalf("unexpected SSE frame: %s", line)
		}
	case <-time.After(time.Second):
		t.Fatal("missing heartbeat SSE snapshot")
	}
}

func TestInstallerDownloadsAndStaticFallback(t *testing.T) {
	assets := t.TempDir()
	wantBinary := []byte("agent")
	if err := os.WriteFile(filepath.Join(assets, "demo-agent-linux-amd64"), wantBinary, 0o600); err != nil {
		t.Fatal(err)
	}
	handler := New(cluster.NewStore(time.Now), Config{BaseURL: "http://10.0.0.8:43127", AssetsDir: assets})

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/join.sh", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "http://10.0.0.8:43127") {
		t.Fatalf("unexpected installer: status=%d body=%s", rec.Code, rec.Body.String())
	}

	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/downloads/agent-linux-amd64", nil))
	if rec.Code != http.StatusOK || rec.Body.String() != string(wantBinary) {
		t.Fatalf("unexpected download: status=%d body=%q", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/downloads/agent-linux-arm64", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("missing asset status=%d", rec.Code)
	}

	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/some/client/route", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "<!doctype html>") {
		t.Fatalf("static fallback status=%d body=%q", rec.Code, rec.Body.String())
	}
}

func TestHealthAndMethodRestrictions(t *testing.T) {
	handler := New(cluster.NewStore(time.Now), Config{})
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("health status=%d", rec.Code)
	}
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/heartbeat", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("method status=%d", rec.Code)
	}
}
