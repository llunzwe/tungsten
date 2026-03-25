package datastructures

import (
	"hash/fnv"
	"math"
)

// BloomFilter implements a Bloom filter
type BloomFilter struct {
	bitArray []bool
	numBits  int
	numHash  int
	hashers  []func([]byte) uint32
}

// NewBloomFilter creates a new Bloom filter
func NewBloomFilter(expectedItems int, falsePositiveRate float64) *BloomFilter {
	// Calculate optimal number of bits
	numBits := int(-float64(expectedItems) * math.Log(falsePositiveRate) / (math.Log(2) * math.Log(2)))

	// Calculate optimal number of hash functions
	numHash := int(float64(numBits) * math.Log(2) / float64(expectedItems))

	if numHash < 1 {
		numHash = 1
	}
	if numBits < 1 {
		numBits = 100
	}

	bf := &BloomFilter{
		bitArray: make([]bool, numBits),
		numBits:  numBits,
		numHash:  numHash,
		hashers:  make([]func([]byte) uint32, numHash),
	}

	// Initialize hash functions
	for i := 0; i < numHash; i++ {
		seed := uint32(i)
		bf.hashers[i] = func(data []byte) uint32 {
			h := fnv.New32a()
			h.Write(data)
			h.Write([]byte{byte(seed)})
			return h.Sum32()
		}
	}

	return bf
}

// Add adds an item to the filter
func (bf *BloomFilter) Add(item []byte) {
	for _, hash := range bf.hashers {
		hashValue := hash(item)
		index := hashValue % uint32(bf.numBits)
		bf.bitArray[index] = true
	}
}

// Contains checks if an item might be in the filter
func (bf *BloomFilter) Contains(item []byte) bool {
	for _, hash := range bf.hashers {
		hashValue := hash(item)
		index := hashValue % uint32(bf.numBits)
		if !bf.bitArray[index] {
			return false
		}
	}
	return true
}

// CountApproximate counts approximate number of items (not standard, but useful)
func (bf *BloomFilter) CountApproximate() int {
	ones := 0
	for _, bit := range bf.bitArray {
		if bit {
			ones++
		}
	}

	if ones == 0 {
		return 0
	}

	// Approximate count: -n * ln(1 - m/n) / k
	// where n = numBits, m = ones, k = numHash
	ratio := float64(ones) / float64(bf.numBits)
	if ratio >= 1.0 {
		return math.MaxInt
	}

	count := -float64(bf.numBits) * math.Log(1.0-ratio) / float64(bf.numHash)
	return int(count)
}

