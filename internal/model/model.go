package model

import "time"

type GPU struct {
	Vendor             string   `json:"vendor"`
	Model              string   `json:"model"`
	Index              int      `json:"index"`
	MemoryTotalBytes   uint64   `json:"memory_total_bytes,omitempty"`
	MemoryUsedBytes    uint64   `json:"memory_used_bytes,omitempty"`
	UtilizationPercent *float64 `json:"utilization_percent,omitempty"`
	TemperatureCelsius *float64 `json:"temperature_celsius,omitempty"`
}

type Node struct {
	ID               string    `json:"id"`
	Hostname         string    `json:"hostname"`
	Addresses        []string  `json:"addresses,omitempty"`
	OSName           string    `json:"os_name,omitempty"`
	OSVersion        string    `json:"os_version,omitempty"`
	Kernel           string    `json:"kernel,omitempty"`
	Architecture     string    `json:"architecture,omitempty"`
	CPUModel         string    `json:"cpu_model,omitempty"`
	CPUCores         int       `json:"cpu_cores"`
	CPUUsagePercent  *float64  `json:"cpu_usage_percent,omitempty"`
	MemoryTotalBytes uint64    `json:"memory_total_bytes"`
	MemoryUsedBytes  uint64    `json:"memory_used_bytes"`
	DiskTotalBytes   uint64    `json:"disk_total_bytes"`
	DiskUsedBytes    uint64    `json:"disk_used_bytes"`
	GPUs             []GPU     `json:"gpus,omitempty"`
	AgentVersion     string    `json:"agent_version,omitempty"`
	CollectedAt      time.Time `json:"collected_at,omitempty"`
	LastSeen         time.Time `json:"last_seen"`
	Online           bool      `json:"online"`
	Simulated        bool      `json:"simulated,omitempty"`
}

type Center struct {
	ID               string    `json:"id"`
	Hostname         string    `json:"hostname"`
	Address          string    `json:"address"`
	Addresses        []string  `json:"addresses,omitempty"`
	OSName           string    `json:"os_name,omitempty"`
	OSVersion        string    `json:"os_version,omitempty"`
	Kernel           string    `json:"kernel,omitempty"`
	Architecture     string    `json:"architecture,omitempty"`
	CPUModel         string    `json:"cpu_model,omitempty"`
	CPUCores         int       `json:"cpu_cores"`
	CPUUsagePercent  *float64  `json:"cpu_usage_percent,omitempty"`
	MemoryTotalBytes uint64    `json:"memory_total_bytes"`
	MemoryUsedBytes  uint64    `json:"memory_used_bytes"`
	DiskTotalBytes   uint64    `json:"disk_total_bytes"`
	DiskUsedBytes    uint64    `json:"disk_used_bytes"`
	GPUs             []GPU     `json:"gpus,omitempty"`
	CollectedAt      time.Time `json:"collected_at,omitempty"`
	Online           bool      `json:"online"`
}

type Topology struct {
	Center      Center    `json:"center"`
	Nodes       []Node    `json:"nodes"`
	GeneratedAt time.Time `json:"generated_at"`
}
