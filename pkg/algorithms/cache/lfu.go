package cache

import (
	"container/list"
	"sync"
)

// LFUCache implements Least Frequently Used cache
type LFUCache struct {
	capacity     int
	freqMap      map[int]*list.List // frequency -> list of nodes
	nodeMap      map[string]*LFUNode
	minFreq      int
	mu           sync.RWMutex
}

// LFUNode represents a node in LFU cache
type LFUNode struct {
	Key       string
	Value     interface{}
	Frequency int
	Element   *list.Element
}

// NewLFUCache creates a new LFU cache
func NewLFUCache(capacity int) *LFUCache {
	if capacity <= 0 {
		capacity = 100
	}
	return &LFUCache{
		capacity: capacity,
		freqMap:  make(map[int]*list.List),
		nodeMap:  make(map[string]*LFUNode),
		minFreq:  0,
	}
}

// Get retrieves a value from cache
func (lfu *LFUCache) Get(key string) (interface{}, bool) {
	lfu.mu.Lock()
	defer lfu.mu.Unlock()

	node, exists := lfu.nodeMap[key]
	if !exists {
		return nil, false
	}

	// Update frequency
	lfu.updateFrequency(node)

	return node.Value, true
}

// Put stores a value in cache
func (lfu *LFUCache) Put(key string, value interface{}) {
	lfu.mu.Lock()
	defer lfu.mu.Unlock()

	// If key exists, update value and frequency
	if node, exists := lfu.nodeMap[key]; exists {
		node.Value = value
		lfu.updateFrequency(node)
		return
	}

	// If cache is full, evict least frequently used
	if len(lfu.nodeMap) >= lfu.capacity {
		lfu.evict()
	}

	// Create new node
	node := &LFUNode{
		Key:       key,
		Value:     value,
		Frequency: 1,
	}

	// Add to frequency 1 list
	if lfu.freqMap[1] == nil {
		lfu.freqMap[1] = list.New()
	}
	node.Element = lfu.freqMap[1].PushFront(node)
	lfu.nodeMap[key] = node
	lfu.minFreq = 1
}

// updateFrequency updates node frequency
func (lfu *LFUCache) updateFrequency(node *LFUNode) {
	// Remove from current frequency list
	if node.Element != nil {
		lfu.freqMap[node.Frequency].Remove(node.Element)
	}

	// Increase frequency
	node.Frequency++

	// Add to new frequency list
	if lfu.freqMap[node.Frequency] == nil {
		lfu.freqMap[node.Frequency] = list.New()
	}
	node.Element = lfu.freqMap[node.Frequency].PushFront(node)

	// Update minFreq if needed
	if lfu.freqMap[lfu.minFreq] == nil || lfu.freqMap[lfu.minFreq].Len() == 0 {
		lfu.minFreq = node.Frequency
	}
}

// evict removes least frequently used item
func (lfu *LFUCache) evict() {
	if lfu.freqMap[lfu.minFreq] == nil || lfu.freqMap[lfu.minFreq].Len() == 0 {
		return
	}

	// Remove last element (LRU within same frequency)
	last := lfu.freqMap[lfu.minFreq].Back()
	if last != nil {
		node := last.Value.(*LFUNode)
		delete(lfu.nodeMap, node.Key)
		lfu.freqMap[lfu.minFreq].Remove(last)
	}
}

// Delete removes a key from cache
func (lfu *LFUCache) Delete(key string) {
	lfu.mu.Lock()
	defer lfu.mu.Unlock()

	node, exists := lfu.nodeMap[key]
	if !exists {
		return
	}

	// Remove from frequency list
	if node.Element != nil {
		lfu.freqMap[node.Frequency].Remove(node.Element)
	}

	delete(lfu.nodeMap, key)
}

// Size returns current cache size
func (lfu *LFUCache) Size() int {
	lfu.mu.RLock()
	defer lfu.mu.RUnlock()
	return len(lfu.nodeMap)
}

// Clear clears the cache
func (lfu *LFUCache) Clear() {
	lfu.mu.Lock()
	defer lfu.mu.Unlock()

	lfu.freqMap = make(map[int]*list.List)
	lfu.nodeMap = make(map[string]*LFUNode)
	lfu.minFreq = 0
}
