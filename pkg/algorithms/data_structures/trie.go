package datastructures

// Trie implements a trie (prefix tree)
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

// Insert inserts a word into the trie
func (t *Trie) Insert(word string, value interface{}) {
	node := t.root
	for _, char := range word {
		if node.children[char] == nil {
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

// Search searches for a word in the trie
func (t *Trie) Search(word string) (interface{}, bool) {
	node := t.root
	for _, char := range word {
		if node.children[char] == nil {
			return nil, false
		}
		node = node.children[char]
	}
	return node.value, node.isEnd
}

// StartsWith checks if any word starts with the prefix
func (t *Trie) StartsWith(prefix string) bool {
	node := t.root
	for _, char := range prefix {
		if node.children[char] == nil {
			return false
		}
		node = node.children[char]
	}
	return true
}

// GetAllWithPrefix returns all words with the given prefix
func (t *Trie) GetAllWithPrefix(prefix string) []string {
	node := t.root
	for _, char := range prefix {
		if node.children[char] == nil {
			return []string{}
		}
		node = node.children[char]
	}

	words := make([]string, 0)
	t.collectWords(node, prefix, &words)
	return words
}

// collectWords collects all words from a node
func (t *Trie) collectWords(node *TrieNode, prefix string, words *[]string) {
	if node.isEnd {
		*words = append(*words, prefix)
	}

	for char, child := range node.children {
		t.collectWords(child, prefix+string(char), words)
	}
}

// Delete deletes a word from the trie
func (t *Trie) Delete(word string) bool {
	return t.deleteHelper(t.root, word, 0)
}

// deleteHelper recursively deletes a word
func (t *Trie) deleteHelper(node *TrieNode, word string, index int) bool {
	if index == len(word) {
		if !node.isEnd {
			return false
		}
		node.isEnd = false
		return len(node.children) == 0
	}

	char := rune(word[index])
	child, exists := node.children[char]
	if !exists {
		return false
	}

	shouldDelete := t.deleteHelper(child, word, index+1)

	if shouldDelete {
		delete(node.children, char)
		return len(node.children) == 0 && !node.isEnd
	}

	return false
}

