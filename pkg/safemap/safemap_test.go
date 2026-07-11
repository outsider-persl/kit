package safemap

import (
	"sync"
	"testing"
)

func TestMap_SetGet(t *testing.T) {
	m := New[string, int]()
	m.Set("a", 1)
	v, ok := m.Get("a")
	if !ok || v != 1 {
		t.Fatalf("expected (1, true), got (%d, %v)", v, ok)
	}
}

func TestMap_GetMissing(t *testing.T) {
	m := New[string, int]()
	_, ok := m.Get("nonexistent")
	if ok {
		t.Fatal("expected false for missing key")
	}
}

func TestMap_Delete(t *testing.T) {
	m := New[string, int]()
	m.Set("x", 42)
	m.Delete("x")
	if _, ok := m.Get("x"); ok {
		t.Fatal("expected key to be deleted")
	}
}

func TestMap_Len(t *testing.T) {
	m := New[int, string]()
	if m.Len() != 0 {
		t.Fatal("expected Len 0 for empty map")
	}
	m.Set(1, "one")
	m.Set(2, "two")
	if m.Len() != 2 {
		t.Fatalf("expected Len 2, got %d", m.Len())
	}
}

func TestMap_Keys(t *testing.T) {
	m := New[int, string]()
	m.Set(1, "one")
	m.Set(2, "two")
	keys := m.Keys()
	if len(keys) != 2 {
		t.Fatalf("expected 2 keys, got %d", len(keys))
	}
}

func TestMap_Concurrency(t *testing.T) {
	m := New[int, int]()
	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			m.Set(n, n*2)
		}(i)
	}
	wg.Wait()
	if m.Len() != 100 {
		t.Fatalf("expected Len 100, got %d", m.Len())
	}
}

func TestMap_DifferentTypes(t *testing.T) {
	m := New[int, string]()
	m.Set(1, "hello")
	v, _ := m.Get(1)
	if v != "hello" {
		t.Fatalf("expected 'hello', got %s", v)
	}

	m2 := New[string, float64]()
	m2.Set("pi", 3.14)
	if val, _ := m2.Get("pi"); val != 3.14 {
		t.Fatalf("expected 3.14, got %f", val)
	}
}

func TestMap_KeysEmpty(t *testing.T) {
	m := New[string, int]()
	keys := m.Keys()
	if len(keys) != 0 {
		t.Fatalf("expected 0 keys, got %d", len(keys))
	}
}

func TestMap_Range(t *testing.T) {
	m := New[string, int]()
	m.Set("a", 1)
	m.Set("b", 2)
	sum := 0
	m.Range(func(_ string, v int) bool {
		sum += v
		return true
	})
	if sum != 3 {
		t.Fatalf("expected sum 3, got %d", sum)
	}
}

func TestMap_RangeEarlyExit(t *testing.T) {
	m := New[string, int]()
	m.Set("a", 1)
	m.Set("b", 2)
	count := 0
	m.Range(func(_ string, _ int) bool {
		count++
		return false // 首次即退出
	})
	if count != 1 {
		t.Fatalf("expected count 1, got %d", count)
	}
}

func TestMap_GetOrSet(t *testing.T) {
	m := New[string, int]()
	v, existed := m.GetOrSet("x", 42)
	if existed || v != 42 {
		t.Fatalf("expected (42, false), got (%d, %v)", v, existed)
	}
	v, existed = m.GetOrSet("x", 99)
	if !existed || v != 42 {
		t.Fatalf("expected (42, true), got (%d, %v)", v, existed)
	}
}
