package agent

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestCollectorReturnsPartialLinuxInventoryWithoutGPUCommands(t *testing.T) {
	root := t.TempDir()
	writeFixture(t, root, "etc/machine-id", "machine-123\n")
	writeFixture(t, root, "etc/os-release", "NAME=\"Ubuntu\"\nVERSION_ID=\"24.04\"\n")
	writeFixture(t, root, "proc/cpuinfo", "processor: 0\nmodel name: Test CPU\nprocessor: 1\n")
	writeFixture(t, root, "proc/meminfo", "MemTotal: 1000 kB\nMemAvailable: 250 kB\n")
	writeFixture(t, root, "proc/stat", "cpu 10 0 10 80\n")
	writeFixture(t, root, "proc/sys/kernel/osrelease", "6.8.0-test\n")

	now := time.Unix(123, 0)
	collector := &Collector{
		root:      root,
		hostname:  func() (string, error) { return "compute-1", nil },
		addresses: func() []string { return []string{"10.0.0.7"} },
		runner:    func(context.Context, string, ...string) ([]byte, error) { return nil, os.ErrNotExist },
		now:       func() time.Time { return now },
		disk:      func(string) (uint64, uint64) { return 2000, 500 },
	}

	got, err := collector.Collect(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != "machine-123" || got.Hostname != "compute-1" {
		t.Fatalf("unexpected identity: %#v", got)
	}
	if got.OSName != "Ubuntu" || got.OSVersion != "24.04" || got.Kernel != "6.8.0-test" {
		t.Fatalf("unexpected OS: %#v", got)
	}
	if got.CPUModel != "Test CPU" || got.CPUCores != 2 {
		t.Fatalf("unexpected CPU: %#v", got)
	}
	if got.MemoryTotalBytes != 1000*1024 || got.MemoryUsedBytes != 750*1024 {
		t.Fatalf("unexpected memory: %#v", got)
	}
	if got.DiskTotalBytes != 2000 || got.DiskUsedBytes != 500 || len(got.GPUs) != 0 {
		t.Fatalf("unexpected disk/GPU: %#v", got)
	}
	if got.AgentVersion == "" || !got.CollectedAt.Equal(now.UTC()) {
		t.Fatalf("unexpected metadata: %#v", got)
	}
}

func TestCollectorComputesCPUUsageAcrossHeartbeats(t *testing.T) {
	root := t.TempDir()
	writeFixture(t, root, "proc/stat", "cpu 10 0 10 80\n")
	collector := &Collector{
		root:      root,
		hostname:  func() (string, error) { return "node", nil },
		addresses: func() []string { return nil },
		runner:    func(context.Context, string, ...string) ([]byte, error) { return nil, os.ErrNotExist },
		now:       time.Now,
		disk:      func(string) (uint64, uint64) { return 0, 0 },
	}
	first, _ := collector.Collect(context.Background())
	if first.CPUUsagePercent != nil {
		t.Fatalf("first sample must be unavailable: %#v", first.CPUUsagePercent)
	}
	writeFixture(t, root, "proc/stat", "cpu 30 0 30 140\n")
	second, _ := collector.Collect(context.Background())
	if second.CPUUsagePercent == nil || *second.CPUUsagePercent != 40 {
		t.Fatalf("second sample=%#v", second.CPUUsagePercent)
	}
}

func writeFixture(t *testing.T, root, name, contents string) {
	t.Helper()
	path := filepath.Join(root, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(contents), 0o644); err != nil {
		t.Fatal(err)
	}
}
