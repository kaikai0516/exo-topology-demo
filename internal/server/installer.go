package server

import "fmt"

func Installer(baseURL string) string {
	return fmt.Sprintf(`#!/bin/sh
set -eu

[ "$(id -u)" -eq 0 ] || {
  echo "this installer must be run as root" >&2
  exit 1
}

case "$(uname -m)" in
  x86_64) asset="agent-linux-amd64" ;;
  aarch64|arm64) asset="agent-linux-arm64" ;;
  *) echo "unsupported architecture: $(uname -m)" >&2; exit 1 ;;
esac

tmp="$(mktemp)"
trap 'rm -f "$tmp"' EXIT
curl -fsSL "%s/downloads/$asset" -o "$tmp"
install -m 0755 "$tmp" /usr/local/bin/exo-demo-agent

cat > /etc/systemd/system/exo-demo-agent.service <<'EOF'
[Unit]
Description=exo topology demo agent
After=network-online.target
Wants=network-online.target

[Service]
ExecStart=/usr/local/bin/exo-demo-agent --server %s
Restart=always
RestartSec=5

[Install]
WantedBy=multi-user.target
EOF

systemctl daemon-reload
systemctl enable --now exo-demo-agent.service
`, baseURL, baseURL)
}
