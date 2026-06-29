package agent

import (
	"bufio"
	"net"
	"sort"
	"strconv"
	"strings"
)

type cpuTimes struct {
	total uint64
	idle  uint64
}

func parseOSRelease(contents string) (name, version string) {
	values := make(map[string]string)
	scanner := bufio.NewScanner(strings.NewReader(contents))
	for scanner.Scan() {
		key, value, ok := strings.Cut(scanner.Text(), "=")
		if !ok {
			continue
		}
		values[strings.TrimSpace(key)] = strings.Trim(strings.TrimSpace(value), `"'`)
	}
	name = values["NAME"]
	if name == "" {
		name = values["PRETTY_NAME"]
	}
	return name, values["VERSION_ID"]
}

func parseCPUInfo(contents string) (modelName string, cores int) {
	scanner := bufio.NewScanner(strings.NewReader(contents))
	for scanner.Scan() {
		key, value, ok := strings.Cut(scanner.Text(), ":")
		if !ok {
			continue
		}
		switch strings.TrimSpace(strings.ToLower(key)) {
		case "processor":
			cores++
		case "model name", "hardware":
			if modelName == "" {
				modelName = strings.TrimSpace(value)
			}
		}
	}
	return modelName, cores
}

func parseMemInfo(contents string) (total, used uint64) {
	values := make(map[string]uint64)
	scanner := bufio.NewScanner(strings.NewReader(contents))
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) < 2 {
			continue
		}
		value, err := strconv.ParseUint(fields[1], 10, 64)
		if err == nil {
			values[strings.TrimSuffix(fields[0], ":")] = value * 1024
		}
	}
	total = values["MemTotal"]
	available := values["MemAvailable"]
	if available == 0 {
		available = values["MemFree"] + values["Buffers"] + values["Cached"]
	}
	if total > available {
		used = total - available
	}
	return total, used
}

func parseCPUStat(contents string) (cpuTimes, bool) {
	for _, line := range strings.Split(contents, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 5 || fields[0] != "cpu" {
			continue
		}
		var values []uint64
		for _, field := range fields[1:] {
			value, err := strconv.ParseUint(field, 10, 64)
			if err != nil {
				return cpuTimes{}, false
			}
			values = append(values, value)
		}
		var total uint64
		for _, value := range values {
			total += value
		}
		idle := values[3]
		if len(values) > 4 {
			idle += values[4]
		}
		return cpuTimes{total: total, idle: idle}, true
	}
	return cpuTimes{}, false
}

func cpuUsage(previous, current cpuTimes) *float64 {
	if current.total <= previous.total {
		return nil
	}
	totalDelta := current.total - previous.total
	var idleDelta uint64
	if current.idle >= previous.idle {
		idleDelta = current.idle - previous.idle
	}
	value := 100 * float64(totalDelta-idleDelta) / float64(totalDelta)
	if value < 0 {
		value = 0
	}
	if value > 100 {
		value = 100
	}
	return &value
}

func stableID(machineID, hostname string) string {
	if id := strings.TrimSpace(machineID); id != "" {
		return id
	}
	return strings.TrimSpace(hostname)
}

func hostnameOrFallback(hostname, fallback string) string {
	if hostname = strings.TrimSpace(hostname); hostname != "" {
		return hostname
	}
	return fallback
}

func filterAddresses(addresses []string) []string {
	seen := make(map[string]struct{})
	var result []string
	for _, address := range addresses {
		host := address
		if parsed, _, err := net.ParseCIDR(address); err == nil {
			host = parsed.String()
		}
		ip := net.ParseIP(host)
		if ip == nil || ip.IsLoopback() || ip.IsUnspecified() {
			continue
		}
		if _, ok := seen[host]; ok {
			continue
		}
		seen[host] = struct{}{}
		result = append(result, host)
	}
	sort.Strings(result)
	return result
}

func interfaceAddresses() []string {
	var addresses []string
	interfaces, err := net.Interfaces()
	if err != nil {
		return nil
	}
	for _, iface := range interfaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, address := range addrs {
			addresses = append(addresses, address.String())
		}
	}
	return filterAddresses(addresses)
}
