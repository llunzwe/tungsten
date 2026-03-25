package algorithms

import (
	"container/heap"
	"errors"
	"fmt"
)

// Advanced data structures for SmartSure platform

// PriorityQueue implements a priority queue using heap
type PriorityQueue struct {
	items []PriorityItem
}

// PriorityItem represents an item in the priority queue
type PriorityItem struct {
	Value    interface{}
	Priority float64
	Index    int
}

// Len returns the length of the priority queue
func (pq PriorityQueue) Len() int { return len(pq.items) }

// Less compares two items (higher priority first)
func (pq PriorityQueue) Less(i, j int) bool {
	return pq.items[i].Priority > pq.items[j].Priority
}

// Swap swaps two items in the queue
func (pq PriorityQueue) Swap(i, j int) {
	pq.items[i], pq.items[j] = pq.items[j], pq.items[i]
	pq.items[i].Index = i
	pq.items[j].Index = j
}

// Push adds an item to the queue
func (pq *PriorityQueue) Push(x interface{}) {
	n := len(pq.items)
	item := x.(PriorityItem)
	item.Index = n
	pq.items = append(pq.items, item)
}

// Pop removes and returns the highest priority item
func (pq *PriorityQueue) Pop() interface{} {
	old := pq.items
	n := len(old)
	item := old[n-1]
	item.Index = -1
	pq.items = old[0 : n-1]
	return item
}

// NewPriorityQueue creates a new priority queue
func NewPriorityQueue() *PriorityQueue {
	pq := &PriorityQueue{items: make([]PriorityItem, 0)}
	heap.Init(pq)
	return pq
}

// Insert adds an item with priority to the queue
func (pq *PriorityQueue) Insert(value interface{}, priority float64) {
	item := PriorityItem{
		Value:    value,
		Priority: priority,
	}
	heap.Push(pq, item)
}

// ExtractMax removes and returns the highest priority item
func (pq *PriorityQueue) ExtractMax() (interface{}, error) {
	if pq.Len() == 0 {
		return nil, errors.New("priority queue is empty")
	}
	item := heap.Pop(pq).(PriorityItem)
	return item.Value, nil
}

// Peek returns the highest priority item without removing it
func (pq *PriorityQueue) Peek() (interface{}, error) {
	if pq.Len() == 0 {
		return nil, errors.New("priority queue is empty")
	}
	return pq.items[0].Value, nil
}

// Trie implements a trie data structure for string operations
type Trie struct {
	root *TrieNode
}

// TrieNode represents a node in the trie
type TrieNode struct {
	children map[rune]*TrieNode
	isEnd    bool
	value    interface{}
}

// NewTrie creates a new trie
func NewTrie() *Trie {
	return &Trie{
		root: &TrieNode{
			children: make(map[rune]*TrieNode),
			isEnd:    false,
		},
	}
}

// Insert adds a word to the trie
func (t *Trie) Insert(word string, value interface{}) {
	node := t.root
	for _, char := range word {
		if _, exists := node.children[char]; !exists {
			node.children[char] = &TrieNode{
				children: make(map[rune]*TrieNode),
				isEnd:    false,
			}
		}
		node = node.children[char]
	}
	node.isEnd = true
	node.value = value
}

// Search looks for a word in the trie
func (t *Trie) Search(word string) (interface{}, bool) {
	node := t.root
	for _, char := range word {
		if _, exists := node.children[char]; !exists {
			return nil, false
		}
		node = node.children[char]
	}
	return node.value, node.isEnd
}

// StartsWith checks if any word in the trie starts with the given prefix
func (t *Trie) StartsWith(prefix string) bool {
	node := t.root
	for _, char := range prefix {
		if _, exists := node.children[char]; !exists {
			return false
		}
		node = node.children[char]
	}
	return true
}

// GetWordsWithPrefix returns all words that start with the given prefix
func (t *Trie) GetWordsWithPrefix(prefix string) []string {
	node := t.root
	for _, char := range prefix {
		if _, exists := node.children[char]; !exists {
			return []string{}
		}
		node = node.children[char]
	}

	var words []string
	t.dfs(node, prefix, &words)
	return words
}

func (t *Trie) dfs(node *TrieNode, currentWord string, words *[]string) {
	if node.isEnd {
		*words = append(*words, currentWord)
	}

	for char, child := range node.children {
		t.dfs(child, currentWord+string(char), words)
	}
}

// BloomFilter implements a space-efficient probabilistic data structure
type BloomFilter struct {
	bitArray  []bool
	size      int
	hashFuncs int
}

// NewBloomFilter creates a new bloom filter
func NewBloomFilter(size, hashFuncs int) *BloomFilter {
	return &BloomFilter{
		bitArray:  make([]bool, size),
		size:      size,
		hashFuncs: hashFuncs,
	}
}

// Add adds an element to the bloom filter
func (bf *BloomFilter) Add(data string) {
	for i := 0; i < bf.hashFuncs; i++ {
		hash := bf.hash(data, i)
		bf.bitArray[hash] = true
	}
}

// Contains checks if an element might be in the set
func (bf *BloomFilter) Contains(data string) bool {
	for i := 0; i < bf.hashFuncs; i++ {
		hash := bf.hash(data, i)
		if !bf.bitArray[hash] {
			return false
		}
	}
	return true
}

// hash function for bloom filter
func (bf *BloomFilter) hash(data string, seed int) int {
	hash := seed
	for _, char := range data {
		hash = (hash*31 + int(char)) % bf.size
	}
	return hash
}

// LRUCache implements a Least Recently Used cache
type LRUCache struct {
	capacity int
	cache    map[string]*LRUNode
	head     *LRUNode
	tail     *LRUNode
}

// LRUNode represents a node in the LRU cache
type LRUNode struct {
	key   string
	value interface{}
	prev  *LRUNode
	next  *LRUNode
}

// NewLRUCache creates a new LRU cache
func NewLRUCache(capacity int) *LRUCache {
	head := &LRUNode{}
	tail := &LRUNode{}
	head.next = tail
	tail.prev = head

	return &LRUCache{
		capacity: capacity,
		cache:    make(map[string]*LRUNode),
		head:     head,
		tail:     tail,
	}
}

// Get retrieves a value from the cache
func (lru *LRUCache) Get(key string) (interface{}, bool) {
	if node, exists := lru.cache[key]; exists {
		lru.moveToHead(node)
		return node.value, true
	}
	return nil, false
}

// Put adds or updates a value in the cache
func (lru *LRUCache) Put(key string, value interface{}) {
	if node, exists := lru.cache[key]; exists {
		node.value = value
		lru.moveToHead(node)
	} else {
		newNode := &LRUNode{key: key, value: value}

		if len(lru.cache) >= lru.capacity {
			// Remove least recently used
			tail := lru.removeTail()
			delete(lru.cache, tail.key)
		}

		lru.cache[key] = newNode
		lru.addToHead(newNode)
	}
}

func (lru *LRUCache) addToHead(node *LRUNode) {
	node.prev = lru.head
	node.next = lru.head.next
	lru.head.next.prev = node
	lru.head.next = node
}

func (lru *LRUCache) removeNode(node *LRUNode) {
	node.prev.next = node.next
	node.next.prev = node.prev
}

func (lru *LRUCache) moveToHead(node *LRUNode) {
	lru.removeNode(node)
	lru.addToHead(node)
}

func (lru *LRUCache) removeTail() *LRUNode {
	lastNode := lru.tail.prev
	lru.removeNode(lastNode)
	return lastNode
}

// DisjointSet implements Union-Find data structure
type DisjointSet struct {
	parent []int
	rank   []int
	size   int
}

// NewDisjointSet creates a new disjoint set
func NewDisjointSet(size int) *DisjointSet {
	parent := make([]int, size)
	rank := make([]int, size)

	for i := 0; i < size; i++ {
		parent[i] = i
		rank[i] = 0
	}

	return &DisjointSet{
		parent: parent,
		rank:   rank,
		size:   size,
	}
}

// Find finds the root of the set containing x
func (ds *DisjointSet) Find(x int) int {
	if ds.parent[x] != x {
		ds.parent[x] = ds.Find(ds.parent[x]) // Path compression
	}
	return ds.parent[x]
}

// Union merges the sets containing x and y
func (ds *DisjointSet) Union(x, y int) {
	rootX := ds.Find(x)
	rootY := ds.Find(y)

	if rootX != rootY {
		// Union by rank
		if ds.rank[rootX] < ds.rank[rootY] {
			ds.parent[rootX] = rootY
		} else if ds.rank[rootX] > ds.rank[rootY] {
			ds.parent[rootY] = rootX
		} else {
			ds.parent[rootY] = rootX
			ds.rank[rootX]++
		}
	}
}

// Connected checks if x and y are in the same set
func (ds *DisjointSet) Connected(x, y int) bool {
	return ds.Find(x) == ds.Find(y)
}

// SegmentTree implements a segment tree for range queries
type SegmentTree struct {
	tree []float64
	size int
}

// NewSegmentTree creates a new segment tree
func NewSegmentTree(arr []float64) *SegmentTree {
	size := len(arr)
	tree := make([]float64, 4*size)
	st := &SegmentTree{tree: tree, size: size}
	st.build(arr, 0, 0, size-1)
	return st
}

func (st *SegmentTree) build(arr []float64, node, start, end int) {
	if start == end {
		st.tree[node] = arr[start]
	} else {
		mid := (start + end) / 2
		st.build(arr, 2*node+1, start, mid)
		st.build(arr, 2*node+2, mid+1, end)
		st.tree[node] = st.tree[2*node+1] + st.tree[2*node+2]
	}
}

// Query returns the sum of elements in range [l, r]
func (st *SegmentTree) Query(l, r int) float64 {
	return st.query(0, 0, st.size-1, l, r)
}

func (st *SegmentTree) query(node, start, end, l, r int) float64 {
	if r < start || end < l {
		return 0
	}
	if l <= start && end <= r {
		return st.tree[node]
	}
	mid := (start + end) / 2
	return st.query(2*node+1, start, mid, l, r) + st.query(2*node+2, mid+1, end, l, r)
}

// Update updates the value at index idx
func (st *SegmentTree) Update(idx int, val float64) {
	st.update(0, 0, st.size-1, idx, val)
}

func (st *SegmentTree) update(node, start, end, idx int, val float64) {
	if start == end {
		st.tree[node] = val
	} else {
		mid := (start + end) / 2
		if idx <= mid {
			st.update(2*node+1, start, mid, idx, val)
		} else {
			st.update(2*node+2, mid+1, end, idx, val)
		}
		st.tree[node] = st.tree[2*node+1] + st.tree[2*node+2]
	}
}

// Graph represents a graph data structure
type Graph struct {
	vertices int
	adjList  map[int][]Edge
	directed bool
}

// Edge represents an edge in the graph
type Edge struct {
	To     int
	Weight float64
}

// NewGraph creates a new graph
func NewGraph(vertices int, directed bool) *Graph {
	return &Graph{
		vertices: vertices,
		adjList:  make(map[int][]Edge),
		directed: directed,
	}
}

// AddEdge adds an edge to the graph
func (g *Graph) AddEdge(from, to int, weight float64) {
	g.adjList[from] = append(g.adjList[from], Edge{To: to, Weight: weight})
	if !g.directed {
		g.adjList[to] = append(g.adjList[to], Edge{To: from, Weight: weight})
	}
}

// BFS performs breadth-first search
func (g *Graph) BFS(start int) []int {
	visited := make(map[int]bool)
	queue := []int{start}
	result := []int{}

	visited[start] = true

	for len(queue) > 0 {
		vertex := queue[0]
		queue = queue[1:]
		result = append(result, vertex)

		for _, edge := range g.adjList[vertex] {
			if !visited[edge.To] {
				visited[edge.To] = true
				queue = append(queue, edge.To)
			}
		}
	}

	return result
}

// DFS performs depth-first search
func (g *Graph) DFS(start int) []int {
	visited := make(map[int]bool)
	result := []int{}
	g.dfsHelper(start, visited, &result)
	return result
}

func (g *Graph) dfsHelper(vertex int, visited map[int]bool, result *[]int) {
	visited[vertex] = true
	*result = append(*result, vertex)

	for _, edge := range g.adjList[vertex] {
		if !visited[edge.To] {
			g.dfsHelper(edge.To, visited, result)
		}
	}
}

// Dijkstra finds shortest paths from source to all vertices
func (g *Graph) Dijkstra(source int) map[int]float64 {
	dist := make(map[int]float64)
	pq := NewPriorityQueue()

	// Initialize distances
	for i := 0; i < g.vertices; i++ {
		if i == source {
			dist[i] = 0
		} else {
			dist[i] = float64(^uint(0) >> 1) // Max float64
		}
	}

	pq.Insert(source, 0)

	for pq.Len() > 0 {
		current, _ := pq.ExtractMax()
		u := current.(int)

		for _, edge := range g.adjList[u] {
			v := edge.To
			weight := edge.Weight

			if dist[u]+weight < dist[v] {
				dist[v] = dist[u] + weight
				pq.Insert(v, -dist[v]) // Negative for min-heap behavior
			}
		}
	}

	return dist
}

// String returns a string representation of the graph
func (g *Graph) String() string {
	result := fmt.Sprintf("Graph with %d vertices:\n", g.vertices)
	for vertex, edges := range g.adjList {
		result += fmt.Sprintf("Vertex %d: ", vertex)
		for _, edge := range edges {
			result += fmt.Sprintf("(%d, %.2f) ", edge.To, edge.Weight)
		}
		result += "\n"
	}
	return result
}
