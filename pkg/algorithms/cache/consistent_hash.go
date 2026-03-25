package cache

import (
	"crypto/md5"
	"fmt"
	"hash/crc32"
	"sort"
	"sync"
)

// ConsistentHash implements consistent hashing for distributed caching
type ConsistentHash struct {
	ring       map[uint32]string // hash -> node
	sortedKeys []uint32
	replicas   int
	mu         sync.RWMutex
}

// NewConsistentHash creates a new consistent hash ring
func NewConsistentHash(replicas int) *ConsistentHash {
	if replicas <= 0 {
		replicas = 150 // Default replicas
	}
	return &ConsistentHash{
		ring:     make(map[uint32]string),
		replicas: replicas,
	}
}

// Add adds a node to the hash ring
func (ch *ConsistentHash) Add(node string) {
	ch.mu.Lock()
	defer ch.mu.Unlock()

	for i := 0; i < ch.replicas; i++ {
		hash := ch.hashKey(fmt.Sprintf("%s:%d", node, i))
		ch.ring[hash] = node
	}

	ch.updateSortedKeys()
}

// Remove removes a node from the hash ring
func (ch *ConsistentHash) Remove(node string) {
	ch.mu.Lock()
	defer ch.mu.Unlock()

	for i := 0; i < ch.replicas; i++ {
		hash := ch.hashKey(fmt.Sprintf("%s:%d", node, i))
		delete(ch.ring, hash)
	}

	ch.updateSortedKeys()
}

// Get returns the node responsible for a key
func (ch *ConsistentHash) Get(key string) string {
	ch.mu.RLock()
	defer ch.mu.RUnlock()

	if len(ch.ring) == 0 {
		return ""
	}

	hash := ch.hashKey(key)
	idx := ch.search(hash)

	return ch.ring[ch.sortedKeys[idx]]
}

// GetN returns N nodes responsible for a key (for replication)
func (ch *ConsistentHash) GetN(key string, n int) []string {
	ch.mu.RLock()
	defer ch.mu.RUnlock()

	if len(ch.ring) == 0 {
		return []string{}
	}

	hash := ch.hashKey(key)
	idx := ch.search(hash)

	nodes := make([]string, 0, n)
	seen := make(map[string]bool)

	for i := 0; i < len(ch.sortedKeys) && len(nodes) < n; i++ {
		ringIdx := (idx + i) % len(ch.sortedKeys)
		node := ch.ring[ch.sortedKeys[ringIdx]]
		if !seen[node] {
			nodes = append(nodes, node)
			seen[node] = true
		}
	}

	return nodes
}

// hashKey hashes a key to a position on the ring
func (ch *ConsistentHash) hashKey(key string) uint32 {
	// Use MD5 then CRC32 for better distribution
	md5Hash := md5.Sum([]byte(key))
	return crc32.ChecksumIEEE(md5Hash[:])
}

// search finds the first node with hash >= key hash
func (ch *ConsistentHash) search(hash uint32) int {
	idx := sort.Search(len(ch.sortedKeys), func(i int) bool {
		return ch.sortedKeys[i] >= hash
	})

	if idx == len(ch.sortedKeys) {
		return 0 // Wrap around
	}

	return idx
}

// updateSortedKeys updates the sorted keys array
func (ch *ConsistentHash) updateSortedKeys() {
	ch.sortedKeys = make([]uint32, 0, len(ch.ring))
	for hash := range ch.ring {
		ch.sortedKeys = append(ch.sortedKeys, hash)
	}
	sort.Slice(ch.sortedKeys, func(i, j int) bool {
		return ch.sortedKeys[i] < ch.sortedKeys[j]
	})
}

// GetNodes returns all nodes in the ring
func (ch *ConsistentHash) GetNodes() []string {
	ch.mu.RLock()
	defer ch.mu.RUnlock()

	nodes := make(map[string]bool)
	for _, node := range ch.ring {
		nodes[node] = true
	}

	result := make([]string, 0, len(nodes))
	for node := range nodes {
		result = append(result, node)
	}

	return result
}

// Size returns the number of nodes
func (ch *ConsistentHash) Size() int {
	ch.mu.RLock()
	defer ch.mu.RUnlock()
	return len(ch.GetNodes())
}


