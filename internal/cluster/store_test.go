package cluster

import (
	"testing"
	"time"

	"exo-topology-demo/internal/model"
)

func TestHeartbeatCreatesAndReplacesNode(t *testing.T) {
	now := time.Unix(100, 0)
	store := NewStore(func() time.Time { return now })
	store.Heartbeat(model.Node{ID: "node-1", Hostname: "first"})
	store.Heartbeat(model.Node{ID: "node-1", Hostname: "updated"})

	got := store.Snapshot()
	if len(got.Nodes) != 1 || got.Nodes[0].Hostname != "updated" {
		t.Fatalf("unexpected snapshot: %#v", got)
	}
	if !got.Nodes[0].Online {
		t.Fatal("fresh node must be online")
	}
}

func TestSnapshotMarksNodeOfflineAfterFifteenSeconds(t *testing.T) {
	now := time.Unix(100, 0)
	store := NewStore(func() time.Time { return now })
	store.Heartbeat(model.Node{ID: "node-1"})

	now = now.Add(15 * time.Second)
	if !store.Snapshot().Nodes[0].Online {
		t.Fatal("node exactly fifteen seconds old must be online")
	}
	now = now.Add(time.Nanosecond)
	if store.Snapshot().Nodes[0].Online {
		t.Fatal("node older than fifteen seconds must be offline")
	}
}

func TestSnapshotKeepsSimulatedOnlineNodesAlive(t *testing.T) {
	now := time.Unix(100, 0)
	store := NewStore(func() time.Time { return now })
	store.Seed([]model.Node{
		{ID: "demo-online", Simulated: true, Online: true, LastSeen: now.UTC()},
		{ID: "demo-offline", Simulated: true, Online: false, LastSeen: now.Add(-time.Hour).UTC()},
	})

	now = now.Add(time.Minute)
	snapshot := store.Snapshot()
	if !snapshot.Nodes[1].Online {
		t.Fatal("simulated online node must stay online for demos")
	}
	if snapshot.Nodes[0].Online {
		t.Fatal("simulated offline node must stay offline")
	}
}

func TestHeartbeatPublishesNewestSnapshotWithoutBlocking(t *testing.T) {
	now := time.Unix(100, 0)
	store := NewStore(func() time.Time { return now })
	updates, unsubscribe := store.Subscribe()
	defer unsubscribe()

	store.Heartbeat(model.Node{ID: "node-1", Hostname: "first"})
	store.Heartbeat(model.Node{ID: "node-1", Hostname: "newest"})

	select {
	case got := <-updates:
		if len(got.Nodes) != 1 || got.Nodes[0].Hostname != "newest" {
			t.Fatalf("subscriber received stale snapshot: %#v", got)
		}
	case <-time.After(time.Second):
		t.Fatal("subscriber did not receive snapshot")
	}
}

func TestSnapshotNodesAreSortedAndIndependent(t *testing.T) {
	store := NewStore(time.Now)
	store.Heartbeat(model.Node{ID: "z"})
	store.Heartbeat(model.Node{ID: "a"})

	first := store.Snapshot()
	if first.Nodes[0].ID != "a" || first.Nodes[1].ID != "z" {
		t.Fatalf("nodes not sorted: %#v", first.Nodes)
	}
	first.Nodes[0].Hostname = "mutated"
	if store.Snapshot().Nodes[0].Hostname == "mutated" {
		t.Fatal("snapshot mutation leaked into store")
	}
}
