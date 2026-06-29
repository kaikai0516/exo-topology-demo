import type { ConnectionState, Topology } from "./types";

export type StopTopologyConnection = () => void;

export function connectTopology(
  onSnapshot: (snapshot: Topology) => void,
  onConnection: (state: ConnectionState) => void
): StopTopologyConnection {
  let stopped = false;
  let source: EventSource | undefined;
  let retryTimer: ReturnType<typeof setTimeout> | undefined;
  let acceptingEvents = false;

  const fetchSnapshot = async () => {
    const response = await fetch("/api/topology", {
      headers: { Accept: "application/json" }
    });
    if (!response.ok) {
      throw new Error(`Topology request failed (${response.status})`);
    }
    const snapshot = (await response.json()) as Topology;
    if (!stopped) onSnapshot(snapshot);
  };

  const scheduleReconnect = () => {
    if (stopped || retryTimer) return;
    acceptingEvents = false;
    onConnection("error");
    retryTimer = setTimeout(() => {
      retryTimer = undefined;
      void start();
    }, 1_000);
  };

  const start = async () => {
    if (stopped) return;
    onConnection("connecting");
    try {
      await fetchSnapshot();
      if (stopped) return;

      const nextSource = new EventSource("/api/events");
      source = nextSource;
      nextSource.onopen = () => {
        if (stopped || source !== nextSource) return;
        acceptingEvents = true;
        onConnection("live");
      };
      nextSource.onmessage = (event) => {
        if (stopped || source !== nextSource || !acceptingEvents) return;
        try {
          onSnapshot(JSON.parse(event.data) as Topology);
        } catch {
          onConnection("error");
        }
      };
      nextSource.onerror = () => {
        if (stopped || source !== nextSource) return;
        acceptingEvents = false;
        nextSource.close();
        source = undefined;
        scheduleReconnect();
      };
    } catch {
      scheduleReconnect();
    }
  };

  void start();
  return () => {
    stopped = true;
    acceptingEvents = false;
    if (retryTimer) clearTimeout(retryTimer);
    source?.close();
  };
}
