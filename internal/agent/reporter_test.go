package agent

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"exo-topology-demo/internal/model"
)

func TestReporterSendPostsHeartbeat(t *testing.T) {
	var got model.Node
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/heartbeat" {
			t.Errorf("request=%s %s", r.Method, r.URL.Path)
		}
		if r.Header.Get("Content-Type") != "application/json" {
			t.Errorf("content-type=%q", r.Header.Get("Content-Type"))
		}
		if r.Header.Get("User-Agent") != "exo-demo-agent/"+AgentVersion {
			t.Errorf("user-agent=%q", r.Header.Get("User-Agent"))
		}
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
			t.Error(err)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	reporter := NewReporter(server.URL+"/", staticCollector{})
	if err := reporter.Send(context.Background(), model.Node{ID: "node-1", Hostname: "gpu-01"}); err != nil {
		t.Fatal(err)
	}
	if got.ID != "node-1" || got.Hostname != "gpu-01" {
		t.Fatalf("decoded %#v", got)
	}
	if reporter.client.Timeout != 10*time.Second {
		t.Fatalf("timeout=%s", reporter.client.Timeout)
	}
}

func TestReporterSendReturnsNonSuccessError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "unavailable", http.StatusServiceUnavailable)
	}))
	defer server.Close()
	reporter := NewReporter(server.URL, staticCollector{})
	if err := reporter.Send(context.Background(), model.Node{ID: "node-1"}); err == nil {
		t.Fatal("expected status error")
	}
}

func TestReporterRunSendsImmediatelyAndContinuesAfterErrors(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	received := make(chan struct{}, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		received <- struct{}{}
		w.WriteHeader(http.StatusNoContent)
		cancel()
	}))
	defer server.Close()

	var mu sync.Mutex
	var reported []error
	reporter := NewReporter(server.URL, &sequenceCollector{
		results: []collectResult{
			{err: errors.New("temporary collection failure")},
			{node: model.Node{ID: "node-1"}},
		},
	})
	reporter.interval = time.Millisecond
	reporter.onError = func(err error) {
		mu.Lock()
		reported = append(reported, err)
		mu.Unlock()
	}

	done := make(chan error, 1)
	go func() { done <- reporter.Run(ctx) }()
	select {
	case <-received:
	case <-time.After(time.Second):
		t.Fatal("Run did not retry after immediate collection failure")
	}
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Fatalf("Run error=%v", err)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(reported) == 0 {
		t.Fatal("collection error was not reported")
	}
}

type staticCollector struct{}

func (staticCollector) Collect(context.Context) (model.Node, error) {
	return model.Node{ID: "node-1"}, nil
}

type collectResult struct {
	node model.Node
	err  error
}

type sequenceCollector struct {
	mu      sync.Mutex
	results []collectResult
}

func (c *sequenceCollector) Collect(context.Context) (model.Node, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.results) == 0 {
		return model.Node{ID: "node-1"}, nil
	}
	result := c.results[0]
	c.results = c.results[1:]
	return result.node, result.err
}
