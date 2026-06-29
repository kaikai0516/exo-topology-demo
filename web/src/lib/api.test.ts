import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

import { connectTopology } from "./api";
import type { Topology } from "./types";

const initial: Topology = {
  center: { id: "center", hostname: "center", address: "10.0.0.1", online: true },
  nodes: []
};

const reconnected: Topology = {
  center: initial.center,
  nodes: [{ id: "node-1", hostname: "node-1", online: true }]
};

class FakeEventSource {
  static instances: FakeEventSource[] = [];

  onopen: (() => void) | null = null;
  onmessage: ((event: MessageEvent<string>) => void) | null = null;
  onerror: (() => void) | null = null;
  closed = false;

  constructor(readonly url: string) {
    FakeEventSource.instances.push(this);
  }

  close() {
    this.closed = true;
  }

  open() {
    this.onopen?.();
  }

  message(snapshot: Topology) {
    this.onmessage?.({ data: JSON.stringify(snapshot) } as MessageEvent<string>);
  }

  fail() {
    this.onerror?.();
  }
}

const response = (snapshot: Topology) =>
  Promise.resolve({
    ok: true,
    json: () => Promise.resolve(snapshot)
  } as Response);

const deferredResponse = () => {
  let resolve!: (value: Response) => void;
  const promise = new Promise<Response>((done) => {
    resolve = done;
  });
  return { promise, resolve };
};

const flush = async () => {
  await Promise.resolve();
  await Promise.resolve();
};

describe("connectTopology", () => {
  beforeEach(() => {
    vi.useFakeTimers();
    FakeEventSource.instances = [];
    vi.stubGlobal("EventSource", FakeEventSource);
  });

  afterEach(() => {
    vi.unstubAllGlobals();
    vi.useRealTimers();
  });

  it("retries when the initial topology request fails", async () => {
    const fetchMock = vi
      .fn<typeof fetch>()
      .mockRejectedValueOnce(new Error("temporarily unavailable"))
      .mockImplementationOnce(() => response(initial));
    vi.stubGlobal("fetch", fetchMock);
    const snapshots: Topology[] = [];

    const stop = connectTopology((snapshot) => snapshots.push(snapshot), vi.fn());
    await flush();

    expect(fetchMock).toHaveBeenCalledTimes(1);
    expect(FakeEventSource.instances).toHaveLength(0);

    await vi.runOnlyPendingTimersAsync();
    await flush();

    expect(fetchMock).toHaveBeenCalledTimes(2);
    expect(snapshots).toEqual([initial]);
    expect(FakeEventSource.instances).toHaveLength(1);
    stop();
  });

  it("ignores stale SSE messages until a complete reconnect snapshot arrives", async () => {
    const reconnect = deferredResponse();
    const fetchMock = vi
      .fn<typeof fetch>()
      .mockImplementationOnce(() => response(initial))
      .mockImplementationOnce(() => reconnect.promise);
    vi.stubGlobal("fetch", fetchMock);
    const snapshots: Topology[] = [];

    const stop = connectTopology((snapshot) => snapshots.push(snapshot), vi.fn());
    await flush();
    const originalSource = FakeEventSource.instances[0];
    originalSource.open();
    originalSource.fail();

    await vi.runOnlyPendingTimersAsync();
    await flush();
    originalSource.message({
      center: initial.center,
      nodes: [{ id: "stale", hostname: "stale", online: true }]
    });

    expect(snapshots).toEqual([initial]);
    expect(FakeEventSource.instances).toHaveLength(1);

    reconnect.resolve(await response(reconnected));
    await flush();

    expect(snapshots).toEqual([initial, reconnected]);
    expect(originalSource.closed).toBe(true);
    expect(FakeEventSource.instances).toHaveLength(2);
    stop();
  });
});
