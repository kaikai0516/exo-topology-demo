package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"strconv"
	"syscall"
	"time"

	"exo-topology-demo/internal/agent"
	"exo-topology-demo/internal/cluster"
	"exo-topology-demo/internal/model"
	"exo-topology-demo/internal/network"
	"exo-topology-demo/internal/server"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, os.Args[1:], os.Stdout); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context, args []string, output io.Writer) error {
	flags := flag.NewFlagSet("demo-server", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	host := flags.String("host", "", "advertised dashboard host")
	port := flags.Int("port", 0, "listen port")
	demoCount := flags.Int("demo-nodes", 0, "number of simulated nodes")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if *port < 0 || *port > 65535 {
		return errors.New("--port must be between 0 and 65535")
	}
	if *demoCount < 0 {
		return errors.New("--demo-nodes must not be negative")
	}

	advertisedHost, err := network.AdvertisedHost(*host)
	if err != nil {
		return fmt.Errorf("select advertised host: %w", err)
	}
	listener, err := network.Listen("", *port)
	if err != nil {
		return fmt.Errorf("listen: %w", err)
	}
	defer listener.Close()

	actualPort := listener.Addr().(*net.TCPAddr).Port
	baseURL := "http://" + net.JoinHostPort(advertisedHost, strconv.Itoa(actualPort))
	store := cluster.NewStore(time.Now)
	collector := agent.NewCollector()
	store.SetCenter(buildCenter(ctx, baseURL, collector.Collect))
	store.Seed(demoNodes(*demoCount))

	assetsDir := "."
	if executable, err := os.Executable(); err == nil {
		assetsDir = filepath.Dir(executable)
	}
	httpServer := &http.Server{
		Handler:           server.New(store, server.Config{BaseURL: baseURL, AssetsDir: assetsDir}),
		ReadHeaderTimeout: 5 * time.Second,
	}

	fmt.Fprintf(output, "Dashboard: %s\n", baseURL)
	fmt.Fprintf(output, "Join: curl -fsSL %s/join.sh | sudo bash\n", baseURL)

	errs := make(chan error, 1)
	go func() {
		errs <- httpServer.Serve(listener)
	}()
	select {
	case err := <-errs:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := httpServer.Shutdown(shutdownCtx); err != nil {
			return err
		}
		err := <-errs
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	}
}

func buildCenter(ctx context.Context, baseURL string, collect func(context.Context) (model.Node, error)) model.Center {
	center := model.Center{
		ID:           "center",
		Hostname:     hostname(),
		Address:      baseURL,
		OSName:       runtime.GOOS,
		Architecture: runtime.GOARCH,
		CPUCores:     runtime.NumCPU(),
		Online:       true,
	}
	if collect == nil {
		return center
	}
	node, err := collect(ctx)
	if err != nil {
		return center
	}
	if node.Hostname != "" {
		center.Hostname = node.Hostname
	}
	center.Addresses = append([]string(nil), node.Addresses...)
	if node.OSName != "" {
		center.OSName = node.OSName
	}
	if node.OSVersion != "" {
		center.OSVersion = node.OSVersion
	}
	if node.Kernel != "" {
		center.Kernel = node.Kernel
	}
	if node.Architecture != "" {
		center.Architecture = node.Architecture
	}
	if node.CPUModel != "" {
		center.CPUModel = node.CPUModel
	}
	if node.CPUCores > 0 {
		center.CPUCores = node.CPUCores
	}
	center.CPUUsagePercent = node.CPUUsagePercent
	center.MemoryTotalBytes = node.MemoryTotalBytes
	center.MemoryUsedBytes = node.MemoryUsedBytes
	center.DiskTotalBytes = node.DiskTotalBytes
	center.DiskUsedBytes = node.DiskUsedBytes
	center.GPUs = append([]model.GPU(nil), node.GPUs...)
	if !node.CollectedAt.IsZero() {
		center.CollectedAt = node.CollectedAt.UTC()
	}
	return center
}

func hostname() string {
	name, err := os.Hostname()
	if err != nil || name == "" {
		return "center"
	}
	return name
}

func demoNodes(count int) []model.Node {
	now := time.Now().UTC()
	nodes := make([]model.Node, 0, count)
	for index := 0; index < count; index++ {
		usage := 18.0 + float64(index*7)
		node := model.Node{
			ID:               fmt.Sprintf("demo-%02d", index+1),
			Hostname:         fmt.Sprintf("compute-%02d", index+1),
			Addresses:        []string{fmt.Sprintf("10.42.0.%d", index+11)},
			OSName:           "Ubuntu",
			OSVersion:        "24.04",
			Kernel:           "6.8.0",
			Architecture:     "x86_64",
			CPUModel:         "AMD EPYC 9354P",
			CPUCores:         32,
			CPUUsagePercent:  &usage,
			MemoryTotalBytes: 128 << 30,
			MemoryUsedBytes:  uint64(24+index*5) << 30,
			DiskTotalBytes:   2 << 40,
			DiskUsedBytes:    uint64(280+index*35) << 30,
			AgentVersion:     "demo",
			CollectedAt:      now,
			LastSeen:         now,
			Online:           true,
			Simulated:        true,
		}
		switch index % 3 {
		case 0:
			node.GPUs = []model.GPU{demoGPU("NVIDIA", "NVIDIA RTX 4090", 0, 24<<30)}
		case 1:
			node.GPUs = []model.GPU{demoGPU("AMD", "AMD Radeon PRO W7900", 0, 48<<30)}
		}
		nodes = append(nodes, node)
	}
	if count > 0 {
		nodes[count-1].Online = false
		nodes[count-1].LastSeen = now.Add(-time.Hour)
	}
	return nodes
}

func demoGPU(vendor, name string, index int, memory uint64) model.GPU {
	utilization := 64.0
	temperature := 58.0
	return model.GPU{
		Vendor:             vendor,
		Model:              name,
		Index:              index,
		MemoryTotalBytes:   memory,
		MemoryUsedBytes:    memory / 2,
		UtilizationPercent: &utilization,
		TemperatureCelsius: &temperature,
	}
}
