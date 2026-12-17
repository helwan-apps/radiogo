package cache

import (
	"testing"
	"time"
)

func TestTTLExpires(t *testing.T) {
	c := New[int](20*time.Millisecond, 0)
	c.Set("a", 1)
	if v, ok := c.Get("a"); !ok || v != 1 {
		t.Fatalf("expected hit, got %v %v", v, ok)
	}
	time.Sleep(40 * time.Millisecond)
	if _, ok := c.Get("a"); ok {
		t.Fatal("expected entry to expire")
	}
}

func TestTTLMaxSize(t *testing.T) {
	c := New[int](time.Minute, 2)
	c.Set("a", 1)
	c.Set("b", 2)
	c.Set("c", 3)
	if len(c.items) > 2 {
		t.Fatalf("cache grew past limit: %d", len(c.items))
	}
	if _, ok := c.Get("c"); !ok {
		t.Fatal("newest entry must be kept")
	}
}
