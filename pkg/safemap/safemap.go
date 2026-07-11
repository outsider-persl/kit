// Package safemap 提供并发安全的泛型 map。
package safemap

import "sync"

// Map 是对 sync.RWMutex + map[K]V 的封装，支持并发读写。
type Map[K comparable, V any] struct {
	mu sync.RWMutex
	m  map[K]V
}

// New 创建一个空的并发安全 map。
func New[K comparable, V any]() *Map[K, V] {
	return &Map[K, V]{m: make(map[K]V)}
}

// Set 设置键值对。
func (m *Map[K, V]) Set(key K, value V) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.m[key] = value
}

// Get 返回键对应的值和是否存在。
func (m *Map[K, V]) Get(key K) (V, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	v, ok := m.m[key]
	return v, ok
}

// Delete 删除指定键。
func (m *Map[K, V]) Delete(key K) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.m, key)
}

// Len 返回元素个数。
func (m *Map[K, V]) Len() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.m)
}

// Keys 返回所有键的切片。
func (m *Map[K, V]) Keys() []K {
	m.mu.RLock()
	defer m.mu.RUnlock()
	keys := make([]K, 0, len(m.m))
	for k := range m.m {
		keys = append(keys, k)
	}
	return keys
}

// Range 对 map 中的每个键值对执行 fn，fn 返回 false 时提前终止。
// 注意：在 fn 内部调用 Set/Delete 会导致死锁。
func (m *Map[K, V]) Range(fn func(key K, value V) bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for k, v := range m.m {
		if !fn(k, v) {
			return
		}
	}
}

// GetOrSet 返回键对应的值，若键不存在则设置并返回默认值。
func (m *Map[K, V]) GetOrSet(key K, defaultVal V) (V, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if v, ok := m.m[key]; ok {
		return v, true
	}
	m.m[key] = defaultVal
	return defaultVal, false
}
