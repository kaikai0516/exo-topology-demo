package agent

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"exo-topology-demo/internal/model"
)

const AgentVersion = "dev"

type Collector struct {
	root      string
	hostname  func() (string, error)
	addresses func() []string
	runner    commandRunner
	now       func() time.Time
	disk      func(string) (uint64, uint64)

	mu          sync.Mutex
	previousCPU cpuTimes
	haveCPU     bool
}

func NewCollector() *Collector {
	return &Collector{
		root:      string(filepath.Separator),
		hostname:  os.Hostname,
		addresses: interfaceAddresses,
		runner:    runCommand,
		now:       time.Now,
		disk:      diskUsage,
	}
}

func (c *Collector) Collect(ctx context.Context) (model.Node, error) {
	rawHostname, _ := c.hostname()
	machineID := c.read("etc/machine-id")
	id := stableID(machineID, rawHostname)
	hostname := hostnameOrFallback(rawHostname, id)

	osName, osVersion := parseOSRelease(c.read("etc/os-release"))
	cpuModel, cpuCores := parseCPUInfo(c.read("proc/cpuinfo"))
	memoryTotal, memoryUsed := parseMemInfo(c.read("proc/meminfo"))
	diskTotal, diskUsed := c.disk(string(filepath.Separator))

	node := model.Node{
		ID:               id,
		Hostname:         hostname,
		Addresses:        c.addresses(),
		OSName:           osName,
		OSVersion:        osVersion,
		Kernel:           strings.TrimSpace(c.read("proc/sys/kernel/osrelease")),
		Architecture:     runtime.GOARCH,
		CPUModel:         cpuModel,
		CPUCores:         cpuCores,
		MemoryTotalBytes: memoryTotal,
		MemoryUsedBytes:  memoryUsed,
		DiskTotalBytes:   diskTotal,
		DiskUsedBytes:    diskUsed,
		GPUs:             collectGPUs(ctx, c.runner),
		AgentVersion:     AgentVersion,
		CollectedAt:      c.now().UTC(),
	}

	if currentCPU, ok := parseCPUStat(c.read("proc/stat")); ok {
		c.mu.Lock()
		if c.haveCPU {
			node.CPUUsagePercent = cpuUsage(c.previousCPU, currentCPU)
		}
		c.previousCPU = currentCPU
		c.haveCPU = true
		c.mu.Unlock()
	}
	return node, nil
}

func (c *Collector) read(name string) string {
	path := filepath.Join(c.root, filepath.FromSlash(name))
	contents, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return string(contents)
}
