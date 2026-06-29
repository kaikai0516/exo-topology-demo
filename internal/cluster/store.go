package cluster

import (
	"sort"
	"sync"
	"time"

	"exo-topology-demo/internal/model"
)

const OfflineAfter = 15 * time.Second

type Store struct {
	mu          sync.RWMutex
	now         func() time.Time
	nodes       map[string]model.Node
	center      model.Center
	subscribers map[chan model.Topology]struct{}
}

func NewStore(now func() time.Time) *Store {
	if now == nil {
		now = time.Now
	}
	return &Store{
		now:         now,
		nodes:       make(map[string]model.Node),
		center:      model.Center{ID: "center", Hostname: "center", Online: true},
		subscribers: make(map[chan model.Topology]struct{}),
	}
}

func (s *Store) SetCenter(center model.Center) {
	s.mu.Lock()
	center.Online = true
	s.center = center
	snapshot := s.snapshotLocked()
	s.mu.Unlock()
	s.broadcast(snapshot)
}

func (s *Store) Heartbeat(node model.Node) {
	s.mu.Lock()
	node.LastSeen = s.now().UTC()
	node.Online = true
	s.nodes[node.ID] = cloneNode(node)
	snapshot := s.snapshotLocked()
	s.mu.Unlock()
	s.broadcast(snapshot)
}

func (s *Store) Seed(nodes []model.Node) {
	s.mu.Lock()
	now := s.now().UTC()
	for _, node := range nodes {
		if node.LastSeen.IsZero() {
			node.LastSeen = now
		}
		s.nodes[node.ID] = cloneNode(node)
	}
	snapshot := s.snapshotLocked()
	s.mu.Unlock()
	s.broadcast(snapshot)
}

func (s *Store) Snapshot() model.Topology {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.snapshotLocked()
}

func (s *Store) snapshotLocked() model.Topology {
	now := s.now().UTC()
	nodes := make([]model.Node, 0, len(s.nodes))
	for _, stored := range s.nodes {
		node := cloneNode(stored)
		if node.Simulated {
			node.Online = node.Online && !node.LastSeen.IsZero()
		} else {
			node.Online = !now.After(node.LastSeen.Add(OfflineAfter))
		}
		nodes = append(nodes, node)
	}
	sort.Slice(nodes, func(i, j int) bool { return nodes[i].ID < nodes[j].ID })
	center := s.center
	center.Online = true
	return model.Topology{Center: center, Nodes: nodes, GeneratedAt: now}
}

func (s *Store) Subscribe() (<-chan model.Topology, func()) {
	ch := make(chan model.Topology, 1)
	s.mu.Lock()
	s.subscribers[ch] = struct{}{}
	s.mu.Unlock()

	var once sync.Once
	return ch, func() {
		once.Do(func() {
			s.mu.Lock()
			delete(s.subscribers, ch)
			s.mu.Unlock()
		})
	}
}

func (s *Store) broadcast(snapshot model.Topology) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for ch := range s.subscribers {
		select {
		case ch <- snapshot:
		default:
			select {
			case <-ch:
			default:
			}
			select {
			case ch <- snapshot:
			default:
			}
		}
	}
}

func cloneNode(node model.Node) model.Node {
	node.Addresses = append([]string(nil), node.Addresses...)
	node.GPUs = append([]model.GPU(nil), node.GPUs...)
	return node
}
