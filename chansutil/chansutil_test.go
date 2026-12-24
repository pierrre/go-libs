package chansutil

import (
	"context"
	"slices"
	"testing"

	"github.com/pierrre/assert"
)

func TestIter(t *testing.T) {
	ch := make(chan int, 3)
	ch <- 1
	ch <- 2
	ch <- 3
	close(ch)
	it := Iter(t.Context(), ch)
	for e := range it {
		assert.Equal(t, e, 1)
		break
	}
	res := slices.Collect(it)
	expected := []int{2, 3}
	assert.SliceEqual(t, res, expected)
}

func TestIterContextCancelled(t *testing.T) {
	// The select randomly picks a case when both are ready, so we repeat the test to catch a missing priority check on the context.
	for range 100 {
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		ch := make(chan int, 3)
		ch <- 1
		ch <- 2
		ch <- 3
		close(ch)
		res := slices.Collect(Iter(ctx, ch))
		assert.SliceEmpty(t, res)
		res = slices.Collect(Iter(context.Background(), ch))
		assert.SliceEqual(t, res, []int{1, 2, 3})
	}
}

func TestIterContextCancelledWhileReceiving(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	errChecked := make(chan struct{}, 1)
	spy := &iterContext{Context: ctx, errChecked: errChecked}
	ch := make(chan int) // Nothing ever sends to it.
	done := make(chan []int)
	go func() {
		done <- slices.Collect(Iter(spy, ch))
	}()
	<-errChecked // Iter has checked the context and is entering the select.
	cancel()
	res := <-done
	assert.SliceEmpty(t, res)
}

// iterContext notifies when Err is called, which happens right before Iter enters the select.
type iterContext struct {
	context.Context //nolint:containedctx // It's a test spy.
	errChecked      chan struct{}
}

func (c *iterContext) Err() error {
	select {
	case c.errChecked <- struct{}{}:
	default:
	}
	return c.Context.Err() //nolint:wrapcheck // The error is not wrapped.
}

func TestCollectTo(t *testing.T) {
	ctx := context.Background()
	vs := []int{1, 2, 3}
	it := slices.Values(vs)
	ch := make(chan int, len(vs))
	CollectTo(ctx, it, ch)
	close(ch)
	res := slices.Collect(Iter(ctx, ch))
	assert.SliceEqual(t, res, vs)
}

func TestCollectToContextCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	vs := []int{1, 2, 3}
	it := slices.Values(vs)
	ch := make(chan int)
	CollectTo(ctx, it, ch) // Blocks forever if it does not stop on the cancelled context.
}
