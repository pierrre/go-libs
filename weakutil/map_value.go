package weakutil

import (
	"iter"
	"runtime"
	"weak"

	"github.com/pierrre/go-libs/syncutil"
)

// ValueMap is a map that automatically evicts entries when the value is no longer reachable.
// It is safe for concurrent use.
// The zero value is ready to use.
// If a nil value is set, it is never evicted.
// Additionally, when cleanup is disabled, dead entries are removed from the map every [ValueMap.GetSweepWriteCount] writes.
//
// It implements the same methods as [sync.Map].
type ValueMap[K comparable, V any] struct {
	commonMap[K, valueMapEntry[V]]
	cleanupFunc lazyValue[func(valueMapCleanupArg[K, V])]
}

type valueMapEntry[T any] struct {
	value   weak.Pointer[T]
	cleanup runtime.Cleanup
}

func (e valueMapEntry[T]) stopCleanup() {
	e.cleanup.Stop()
}

func (m *ValueMap[K, V]) getCleanupFunc() func(valueMapCleanupArg[K, V]) {
	return m.cleanupFunc.get(func() func(valueMapCleanupArg[K, V]) {
		return valueMapCleanup
	})
}

func (m *ValueMap[K, V]) newEntry(key K, value *V) valueMapEntry[V] {
	var e valueMapEntry[V]
	if value != nil {
		e.value = weak.Make(value)
		if m.IsCleanupEnabled() {
			e.cleanup = runtime.AddCleanup(value, m.getCleanupFunc(), valueMapCleanupArg[K, V]{
				m:     m.m,
				key:   key,
				value: e.value,
			})
		}
	}
	return e
}

func (m *ValueMap[K, V]) deleteEntry(key K, e valueMapEntry[V]) (deleted bool) {
	e.cleanup.Stop()
	return m.m.CompareAndDelete(key, e)
}

func (m *ValueMap[K, V]) loadValue(key K, e valueMapEntry[V]) (*V, bool) {
	return loadWeak(m, key, e, e.value)
}

type valueMapCleanupArg[K comparable, V any] struct {
	m     *syncutil.Map[K, valueMapEntry[V]]
	key   K
	value weak.Pointer[V]
}

func valueMapCleanup[K comparable, V any](arg valueMapCleanupArg[K, V]) {
	e, ok := arg.m.Load(arg.key)
	if ok && e.value == arg.value {
		arg.m.CompareAndDelete(arg.key, e)
	}
}

func (m *ValueMap[K, V]) sweep() {
	m.Range(func(_ K, _ *V) bool {
		return true
	})
}

// Store is like [sync.Map.Store].
func (m *ValueMap[K, V]) Store(key K, value *V) {
	_, _ = m.Swap(key, value)
}

// Load is like [sync.Map.Load].
func (m *ValueMap[K, V]) Load(key K) (value *V, ok bool) {
	m.ensureInit()
	e, ok := m.m.Load(key)
	if !ok {
		return nil, false
	}
	value, ok = m.loadValue(key, e)
	return value, ok
}

// Delete is like [sync.Map.Delete].
func (m *ValueMap[K, V]) Delete(key K) {
	_, _ = m.LoadAndDelete(key)
}

// Clear is like [sync.Map.Clear].
// It is best-effort with concurrent stores: an entry stored while Clear runs may not be removed.
func (m *ValueMap[K, V]) Clear() {
	m.ensureInit()
	clearMap(m.m, m.deleteEntry)
}

// Swap is like [sync.Map.Swap].
func (m *ValueMap[K, V]) Swap(key K, value *V) (previous *V, loaded bool) {
	m.ensureInit()
	previous, loaded = m.Load(key)
	if loaded && previous == value {
		return previous, true
	}
	e := m.newEntry(key, value)
	e, ok := m.m.Swap(key, e)
	if ok {
		previous, loaded = loadPointer(e.value)
		e.cleanup.Stop()
	}
	m.maybeSweep(m.sweep)
	return previous, loaded
}

// LoadAndDelete is like [sync.Map.LoadAndDelete].
func (m *ValueMap[K, V]) LoadAndDelete(key K) (value *V, loaded bool) {
	m.ensureInit()
	e, ok := m.m.LoadAndDelete(key)
	if ok {
		value, loaded = loadPointer(e.value)
		e.cleanup.Stop()
		m.maybeSweep(m.sweep)
	}
	return value, loaded
}

// LoadOrStore is like [sync.Map.LoadOrStore].
func (m *ValueMap[K, V]) LoadOrStore(key K, value *V) (actual *V, loaded bool) {
	m.ensureInit()
	for {
		e, ok := m.m.Load(key)
		if ok {
			actual, loaded = loadPointer(e.value)
			if loaded {
				return actual, true
			}
		}
		ne := m.newEntry(key, value)
		prev, loaded := m.m.LoadOrStore(key, ne)
		if !loaded {
			m.maybeSweep(m.sweep)
			return value, false
		}
		ne.cleanup.Stop()
		m.loadValue(key, prev)
	}
}

// CompareAndDelete is like [sync.Map.CompareAndDelete].
func (m *ValueMap[K, V]) CompareAndDelete(key K, old *V) (deleted bool) {
	m.ensureInit()
	for {
		e, ok := m.m.Load(key)
		if !ok {
			return false
		}
		v, alive := m.loadValue(key, e)
		if !alive {
			return false
		}
		if v != old {
			return false
		}
		if m.deleteEntry(key, e) {
			m.maybeSweep(m.sweep)
			return true
		}
	}
}

// CompareAndSwap is like [sync.Map.CompareAndSwap].
func (m *ValueMap[K, V]) CompareAndSwap(key K, oldValue, newValue *V) (swapped bool) {
	m.ensureInit()
	for {
		e, ok := m.m.Load(key)
		if !ok {
			return false
		}
		v, alive := m.loadValue(key, e)
		if !alive {
			return false
		}
		if v != oldValue {
			return false
		}
		if oldValue == newValue {
			return true
		}
		ne := m.newEntry(key, newValue)
		swapped = m.m.CompareAndSwap(key, e, ne)
		if swapped {
			ne = e
		}
		ne.cleanup.Stop()
		if swapped {
			m.maybeSweep(m.sweep)
			return true
		}
	}
}

// Range is like [sync.Map.Range].
func (m *ValueMap[K, V]) Range(f func(key K, value *V) bool) {
	m.ensureInit()
	m.m.Range(func(key K, e valueMapEntry[V]) bool {
		value, alive := m.loadValue(key, e)
		if !alive {
			return true
		}
		return f(key, value)
	})
}

// All returns an iterator over all entries in the map.
// See [ValueMap.Range] for more details.
func (m *ValueMap[K, V]) All() iter.Seq2[K, *V] {
	return m.Range
}
