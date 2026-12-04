package cache

import (
	"context"
	"testing"

	"github.com/Template7/common/logger"
	"github.com/alicebob/miniredis/v2"
)

func TestNew(t *testing.T) {
	s := miniredis.RunT(t)
	s.RequireAuth("secret")

	c := New(s.Addr(), "secret", 0, 0, logger.New("error", "console", "test"))
	t.Cleanup(func() { _ = c.Close() })

	if err := c.Set(context.Background(), "k", "v", 0).Err(); err != nil {
		t.Fatal(err)
	}
	if got := s.Exists("k"); !got {
		t.Fatal("the key did not reach redis")
	}
	if c.Options().ReadTimeout.Seconds() != defaultTimeout || c.Options().WriteTimeout.Seconds() != defaultTimeout {
		t.Fatalf("timeouts = %v/%v, want %ds", c.Options().ReadTimeout, c.Options().WriteTimeout, defaultTimeout)
	}
}

func TestNew_PanicsWhenRedisIsDown(t *testing.T) {
	s := miniredis.RunT(t)
	addr := s.Addr()
	s.Close()

	defer func() {
		if recover() == nil {
			t.Fatal("New did not panic")
		}
	}()
	New(addr, "", 1, 1, logger.New("error", "console", "test"))
}
