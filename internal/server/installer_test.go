package server

import (
	"strings"
	"testing"
)

func TestInstallerContainsCompleteSystemdInstallation(t *testing.T) {
	script := Installer("http://10.0.0.8:43127")
	for _, want := range []string{
		"set -eu",
		`[ "$(id -u)" -eq 0 ]`,
		`x86_64) asset="agent-linux-amd64"`,
		`aarch64|arm64) asset="agent-linux-arm64"`,
		"http://10.0.0.8:43127/downloads/$asset",
		"/usr/local/bin/exo-demo-agent",
		"/etc/systemd/system/exo-demo-agent.service",
		"ExecStart=/usr/local/bin/exo-demo-agent --server http://10.0.0.8:43127",
		"Restart=always",
		"systemctl daemon-reload",
		"systemctl enable --now exo-demo-agent.service",
	} {
		if !strings.Contains(script, want) {
			t.Errorf("installer missing %q", want)
		}
	}
}
