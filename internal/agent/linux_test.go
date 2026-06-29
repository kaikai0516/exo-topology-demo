package agent

import (
	"reflect"
	"testing"
)

func TestParseOSRelease(t *testing.T) {
	name, version := parseOSRelease("NAME=\"Ubuntu\"\nVERSION_ID=\"24.04\"\nPRETTY_NAME=\"Ubuntu 24.04 LTS\"\n")
	if name != "Ubuntu" || version != "24.04" {
		t.Fatalf("got %q %q", name, version)
	}
}

func TestParseCPUInfo(t *testing.T) {
	modelName, cores := parseCPUInfo("processor : 0\nmodel name : AMD EPYC 7763\n\nprocessor : 1\nmodel name : AMD EPYC 7763\n")
	if modelName != "AMD EPYC 7763" || cores != 2 {
		t.Fatalf("got %q, %d", modelName, cores)
	}
}

func TestParseMemInfo(t *testing.T) {
	total, used := parseMemInfo("MemTotal:       16384 kB\nMemAvailable:    4096 kB\n")
	if total != 16384*1024 || used != 12288*1024 {
		t.Fatalf("got total=%d used=%d", total, used)
	}
}

func TestParseCPUStat(t *testing.T) {
	got, ok := parseCPUStat("cpu  10 2 3 85 0 0 0 0 0 0\n")
	if !ok || got.total != 100 || got.idle != 85 {
		t.Fatalf("got %#v ok=%v", got, ok)
	}
}

func TestCPUUsage(t *testing.T) {
	got := cpuUsage(cpuTimes{total: 100, idle: 80}, cpuTimes{total: 200, idle: 120})
	if got == nil || *got != 60 {
		t.Fatalf("got %#v", got)
	}
	if cpuUsage(cpuTimes{total: 100, idle: 80}, cpuTimes{total: 100, idle: 80}) != nil {
		t.Fatal("zero interval must be unavailable")
	}
}

func TestNonLoopbackAddresses(t *testing.T) {
	got := filterAddresses([]string{"127.0.0.1/8", "::1/128", "10.2.3.4/24", "2001:db8::7/64"})
	want := []string{"10.2.3.4", "2001:db8::7"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v want %#v", got, want)
	}
}

func TestStableIDPrefersMachineID(t *testing.T) {
	if got := stableID(" abc123 \n", "node-a"); got != "abc123" {
		t.Fatalf("got %q", got)
	}
	if got := stableID("", "node-a"); got != "node-a" {
		t.Fatalf("fallback got %q", got)
	}
}

func TestHostnameFallback(t *testing.T) {
	if got := hostnameOrFallback("", "abc123"); got != "abc123" {
		t.Fatalf("got %q", got)
	}
}
