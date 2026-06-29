package main

import (
	"context"
	"testing"
	"time"

	"exo-topology-demo/internal/model"
)

func TestDemoNodesIncludeHardwareClassesAndOfflineNode(t *testing.T) {
	nodes := demoNodes(5)
	if len(nodes) != 5 {
		t.Fatalf("got %d nodes", len(nodes))
	}
	var nvidia, amd, cpuOnly, offline bool
	for _, node := range nodes {
		if len(node.GPUs) == 0 {
			cpuOnly = true
		}
		for _, gpu := range node.GPUs {
			nvidia = nvidia || gpu.Vendor == "NVIDIA"
			amd = amd || gpu.Vendor == "AMD"
		}
		offline = offline || !node.Online
	}
	if !nvidia || !amd || !cpuOnly || !offline {
		t.Fatalf("missing demo class: nvidia=%v amd=%v cpu=%v offline=%v", nvidia, amd, cpuOnly, offline)
	}
}

func TestBuildCenterCopiesCollectedInventory(t *testing.T) {
	collectedAt := time.Unix(200, 0).UTC()
	center := buildCenter(context.Background(), "http://10.0.0.8:43127", func(context.Context) (model.Node, error) {
		return model.Node{
			ID:               "center-node",
			Hostname:         "center-host",
			Addresses:        []string{"10.0.0.8"},
			OSName:           "Ubuntu",
			OSVersion:        "24.04",
			Kernel:           "6.8.0",
			Architecture:     "amd64",
			CPUModel:         "AMD EPYC",
			CPUCores:         32,
			MemoryTotalBytes: 128 << 30,
			MemoryUsedBytes:  48 << 30,
			DiskTotalBytes:   2 << 40,
			DiskUsedBytes:    400 << 30,
			GPUs:             []model.GPU{{Vendor: "AMD", Model: "MI210"}},
			CollectedAt:      collectedAt,
		}, nil
	})

	if center.Hostname != "center-host" || center.Address != "http://10.0.0.8:43127" {
		t.Fatalf("unexpected center identity: %#v", center)
	}
	if center.CPUCores != 32 || center.OSName != "Ubuntu" || len(center.GPUs) != 1 {
		t.Fatalf("center inventory not copied: %#v", center)
	}
	if got := center.CollectedAt; !got.Equal(collectedAt) {
		t.Fatalf("collected_at=%s", got)
	}
}
