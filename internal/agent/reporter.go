package agent

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"exo-topology-demo/internal/model"
)

const (
	heartbeatInterval = 5 * time.Second
	httpTimeout       = 10 * time.Second
)

type NodeCollector interface {
	Collect(context.Context) (model.Node, error)
}

type Reporter struct {
	serverURL string
	collector NodeCollector
	client    *http.Client
	interval  time.Duration
	onError   func(error)
}

func NewReporter(serverURL string, collector NodeCollector) *Reporter {
	return &Reporter{
		serverURL: strings.TrimRight(serverURL, "/"),
		collector: collector,
		client:    &http.Client{Timeout: httpTimeout},
		interval:  heartbeatInterval,
		onError:   func(error) {},
	}
}

func (r *Reporter) SetErrorHandler(handler func(error)) {
	if handler == nil {
		r.onError = func(error) {}
		return
	}
	r.onError = handler
}

func (r *Reporter) Send(ctx context.Context, node model.Node) error {
	body, err := json.Marshal(node)
	if err != nil {
		return fmt.Errorf("encode heartbeat: %w", err)
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost,
		r.serverURL+"/api/heartbeat", bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("create heartbeat request: %w", err)
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("User-Agent", "exo-demo-agent/"+AgentVersion)
	response, err := r.client.Do(request)
	if err != nil {
		return fmt.Errorf("post heartbeat: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		message, _ := io.ReadAll(io.LimitReader(response.Body, 4<<10))
		return fmt.Errorf("heartbeat status %s: %s", response.Status, strings.TrimSpace(string(message)))
	}
	return nil
}

func (r *Reporter) Run(ctx context.Context) error {
	r.report(ctx)
	ticker := time.NewTicker(r.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			r.report(ctx)
		}
	}
}

func (r *Reporter) report(ctx context.Context) {
	node, err := r.collector.Collect(ctx)
	if err != nil {
		r.onError(fmt.Errorf("collect inventory: %w", err))
		return
	}
	if err := r.Send(ctx, node); err != nil {
		r.onError(err)
	}
}
