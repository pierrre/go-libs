package goroutine

import (
	"context"
	"fmt"
	"slices"
	"testing"
	"testing/synctest"

	"github.com/pierrre/assert"
)

func ExampleChannel() {
	ctx := context.Background()
	in := make(chan int)
	out, w := Channel(ctx, in, 2, func(ctx context.Context, v int) int {
		return v * 2
	})
	go func() {
		defer close(in)
		for _, v := range []int{1, 2, 3, 4, 5} {
			in <- v
		}
	}()
	for v := range out {
		fmt.Println(v)
	}
	w.Wait()
	// Unordered output:
	// 2
	// 4
	// 6
	// 8
	// 10
}

func ExampleChannelOrdered() {
	ctx := context.Background()
	in := make(chan int)
	out, w := ChannelOrdered(ctx, in, 2, func(ctx context.Context, v int) int {
		return v * 2
	})
	go func() {
		defer close(in)
		for _, v := range []int{1, 2, 3, 4, 5} {
			in <- v
		}
	}()
	for v := range out {
		fmt.Println(v)
	}
	w.Wait()
	// Output:
	// 2
	// 4
	// 6
	// 8
	// 10
}

// testChannelSendInput sends the test input values to a channel, then closes it.
func testChannelSendInput(in chan<- int) {
	defer close(in)
	for _, v := range testIterInputInts {
		in <- v
	}
}

func TestChannel(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx := t.Context()
		in := make(chan int)
		workers := 2
		f := func(ctx context.Context, v int) int {
			return v * 2
		}
		out, w := Channel(ctx, in, workers, f)
		go testChannelSendInput(in)
		res := make([]int, 0, len(testIterInputInts))
		for v := range out {
			res = append(res, v)
		}
		w.Wait()
		slices.Sort(res)
		expected := []int{2, 4, 6, 8, 10, 12, 14, 16, 18, 20}
		assert.SliceEqual(t, res, expected)
	})
}

func TestChannelContextCancel(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		runIterTest(t, func(t *testing.T) { //nolint:thelper // This is not a helper.
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			in := make(chan int)
			out, w := Channel(ctx, in, 2, func(ctx context.Context, v int) int {
				return v * 2
			})
			go testChannelSendInput(in)
			for range out {
				cancel() // Cancel while the consumer keeps receiving values.
			}
			w.Wait()
			for range in { // Receive the remaining values to finish the producer goroutine.
			}
		})
	})
}

func TestChannelStopOutput(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		runIterTest(t, func(t *testing.T) { //nolint:thelper // This is not a helper.
			ctx := t.Context()
			in := make(chan int)
			out, w := Channel(ctx, in, 2, func(ctx context.Context, v int) int {
				return v * 2
			})
			go testChannelSendInput(in)
			<-out          // Receive the first value, then stop receiving.
			w.Wait()       // The Waiter must stop the processing.
			for range in { // Receive the remaining values to finish the producer goroutine.
			}
			_, ok := <-out // The output channel is closed.
			assert.False(t, ok)
		})
	})
}

func TestChannelPanic(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		runIterTest(t, func(t *testing.T) { //nolint:thelper // This is not a helper.
			ctx := t.Context()
			in := make(chan int)
			out, w := Channel(ctx, in, 2, func(ctx context.Context, v int) int {
				panic("panic")
			})
			go testChannelSendInput(in)
			assert.Panics(t, func() {
				for range out { // Wait until the output channel is closed.
				}
				w.Wait()
			})
			for range in { // Receive the remaining values to finish the producer goroutine.
			}
		})
	})
}

func TestChannelOrdered(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx := t.Context()
		in := make(chan int)
		workers := 2
		f := func(ctx context.Context, v int) int {
			return v * 2
		}
		out, w := ChannelOrdered(ctx, in, workers, f)
		go testChannelSendInput(in)
		res := make([]int, 0, len(testIterInputInts))
		for v := range out {
			res = append(res, v)
		}
		w.Wait()
		expected := []int{2, 4, 6, 8, 10, 12, 14, 16, 18, 20}
		assert.SliceEqual(t, res, expected)
	})
}
