package cache

import (
	"container/list"
	"math"
	"sync"
)

// ARC implements Adaptive Replacement Cache
type ARC struct {
	p     int // Target size for T1
	c     int // Total cache capacity
	t1    *list.List
	t2    *list.List
	b1    *list.List
	b2    *list.List
	t1Map map[string]*list.Element
	t2Map map[string]*list.Element
	b1Map map[string]*list.Element
	b2Map map[string]*list.Element
	mutex sync.RWMutex
}

// arcEntry represents a cache entry
type arcEntry struct {
	key   string
	value interface{}
}

// NewARC creates a new ARC cache
func NewARC(capacity int) *ARC {
	return &ARC{
		p:     0,
		c:     capacity,
		t1:    list.New(),
		t2:    list.New(),
		b1:    list.New(),
		b2:    list.New(),
		t1Map: make(map[string]*list.Element),
		t2Map: make(map[string]*list.Element),
		b1Map: make(map[string]*list.Element),
		b2Map: make(map[string]*list.Element),
	}
}

// Get retrieves a value from cache
func (arc *ARC) Get(key string) (interface{}, bool) {
	arc.mutex.Lock()
	defer arc.mutex.Unlock()

	// Check T1
	if elem, found := arc.t1Map[key]; found {
		arc.t1.MoveToBack(elem)
		// Move to T2 (promote)
		entry := arc.t1.Remove(elem).(*arcEntry)
		delete(arc.t1Map, key)
		elem = arc.t2.PushBack(entry)
		arc.t2Map[key] = elem
		return entry.value, true
	}

	// Check T2
	if elem, found := arc.t2Map[key]; found {
		arc.t2.MoveToBack(elem)
		return elem.Value.(*arcEntry).value, true
	}

	// Check B1 (ghost cache)
	if _, found := arc.b1Map[key]; found {
		// Adapt: increase p
		delta1 := 1
		if len(arc.b2Map) >= len(arc.b1Map) {
			delta1 = len(arc.b2Map) / len(arc.b1Map)
		}
		arc.p = int(math.Min(float64(arc.c), float64(arc.p+delta1)))
		arc.replace(false)
		arc.b1.Remove(arc.b1Map[key])
		delete(arc.b1Map, key)
		// Add to T2
		entry := &arcEntry{key: key, value: nil} // Will be set by caller
		elem := arc.t2.PushBack(entry)
		arc.t2Map[key] = elem
		return nil, false
	}

	// Check B2 (ghost cache)
	if _, found := arc.b2Map[key]; found {
		// Adapt: decrease p
		delta2 := 1
		if len(arc.b1Map) >= len(arc.b2Map) {
			delta2 = len(arc.b1Map) / len(arc.b2Map)
		}
		arc.p = int(math.Max(0, float64(arc.p-delta2)))
		arc.replace(true)
		arc.b2.Remove(arc.b2Map[key])
		delete(arc.b2Map, key)
		// Add to T2
		entry := &arcEntry{key: key, value: nil} // Will be set by caller
		elem := arc.t2.PushBack(entry)
		arc.t2Map[key] = elem
		return nil, false
	}

	return nil, false
}

// Put stores a value in cache
func (arc *ARC) Put(key string, value interface{}) {
	arc.mutex.Lock()
	defer arc.mutex.Unlock()

	// Check if already in T1 or T2
	if elem, found := arc.t1Map[key]; found {
		entry := elem.Value.(*arcEntry)
		entry.value = value
		arc.t1.MoveToBack(elem)
		return
	}

	if elem, found := arc.t2Map[key]; found {
		entry := elem.Value.(*arcEntry)
		entry.value = value
		arc.t2.MoveToBack(elem)
		return
	}

	// New entry
	entry := &arcEntry{key: key, value: value}

	// Check if we need to replace
	if arc.t1.Len()+arc.t2.Len() >= arc.c {
		if arc.t1.Len() > 0 && (arc.t1.Len() > arc.p || (arc.b2Map[key] != nil && arc.t1.Len() == arc.p)) {
			arc.replace(false)
		} else {
			arc.replace(true)
		}
	}

	// Add to T1
	elem := arc.t1.PushBack(entry)
	arc.t1Map[key] = elem
}

// replace performs cache replacement
func (arc *ARC) replace(inB2 bool) {
	if arc.t1.Len() > 0 && (arc.t1.Len() > arc.p || (inB2 && arc.t1.Len() == arc.p)) {
		// Remove from T1, add to B1
		if arc.t1.Len() > 0 {
			elem := arc.t1.Front()
			entry := arc.t1.Remove(elem).(*arcEntry)
			delete(arc.t1Map, entry.key)
			b1Elem := arc.b1.PushBack(entry)
			arc.b1Map[entry.key] = b1Elem
			if arc.b1.Len() > arc.c {
				oldElem := arc.b1.Front()
				oldEntry := arc.b1.Remove(oldElem).(*arcEntry)
				delete(arc.b1Map, oldEntry.key)
			}
		}
	} else {
		// Remove from T2, add to B2
		if arc.t2.Len() > 0 {
			elem := arc.t2.Front()
			entry := arc.t2.Remove(elem).(*arcEntry)
			delete(arc.t2Map, entry.key)
			b2Elem := arc.b2.PushBack(entry)
			arc.b2Map[entry.key] = b2Elem
			if arc.b2.Len() > arc.c {
				oldElem := arc.b2.Front()
				oldEntry := arc.b2.Remove(oldElem).(*arcEntry)
				delete(arc.b2Map, oldEntry.key)
			}
		}
	}
}

// Delete removes a key from cache
func (arc *ARC) Delete(key string) {
	arc.mutex.Lock()
	defer arc.mutex.Unlock()

	if elem, found := arc.t1Map[key]; found {
		arc.t1.Remove(elem)
		delete(arc.t1Map, key)
	}
	if elem, found := arc.t2Map[key]; found {
		arc.t2.Remove(elem)
		delete(arc.t2Map, key)
	}
	if elem, found := arc.b1Map[key]; found {
		arc.b1.Remove(elem)
		delete(arc.b1Map, key)
	}
	if elem, found := arc.b2Map[key]; found {
		arc.b2.Remove(elem)
		delete(arc.b2Map, key)
	}
}

// Size returns the current cache size
func (arc *ARC) Size() int {
	arc.mutex.RLock()
	defer arc.mutex.RUnlock()
	return arc.t1.Len() + arc.t2.Len()
}

// Clear clears the cache
func (arc *ARC) Clear() {
	arc.mutex.Lock()
	defer arc.mutex.Unlock()
	arc.t1 = list.New()
	arc.t2 = list.New()
	arc.b1 = list.New()
	arc.b2 = list.New()
	arc.t1Map = make(map[string]*list.Element)
	arc.t2Map = make(map[string]*list.Element)
	arc.b1Map = make(map[string]*list.Element)
	arc.b2Map = make(map[string]*list.Element)
	arc.p = 0
}

