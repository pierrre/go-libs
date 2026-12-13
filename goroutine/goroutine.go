// Package goroutine runs functions in goroutines, and propagates panics and calls to [runtime.Goexit] to the caller.
//
//   - Start goroutines: [Start], [StartWithCancel], [StartN], [StartNWithCancel], [RunN].
//   - Process iterators: [Iter], [IterOrdered], [Iter2], [Iter2Ordered], [WithError].
//   - Process channels: [Channel], [ChannelOrdered].
//   - Process slices: [Slice], [SliceError], [SliceFunc], [SliceFuncError].
//   - Process maps: [Map], [MapError], [MapFunc], [MapFuncError].
//   - Run services: [Services].
package goroutine

import (
	"context"
	"errors"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"sync"
	"sync/atomic"

	"github.com/pierrre/go-libs/funcutil"
)

// Waiter is an interface for waiting for goroutines to finish.
//
// Wait blocks until all goroutines are finished.
// It propagates panics or calls to [runtime.Goexit] from the goroutines to the caller.
// The panicked value is wrapped in a [github.com/pierrre/go-libs/panicutil.Error] before being re-panicked.
// The propagation behavior can be configured with [TerminationPropagationEnabled] or [WithTerminationPropagation].
type Waiter interface {
	Wait()
}

type waiterFunc func()

func (f waiterFunc) Wait() { f() }

// Start executes a function in a new goroutine.
// The caller must call the returned [Waiter].
func Start(ctx context.Context, f func(ctx context.Context)) Waiter {
	if isTerminationPropagationEnabled(ctx) {
		return startWithPropagation(ctx, f)
	}
	return startSimple(ctx, f)
}

func startWithPropagation(ctx context.Context, f func(ctx context.Context)) Waiter {
	res := new(startResult)
	res.wg.Add(1)
	go func() {
		funcutil.Call(
			func() { f(ctx) },
			func(goexit bool, panicErr error) {
				res.goexit = goexit
				res.panicErr = panicErr
				res.wg.Done()
			},
		)
	}()
	return res
}

func startSimple(ctx context.Context, f func(ctx context.Context)) Waiter {
	wg := new(sync.WaitGroup)
	wg.Go(func() { f(ctx) })
	return wg
}

type startResult struct {
	wg       sync.WaitGroup
	goexit   bool
	panicErr error
}

func (res *startResult) Wait() {
	res.wg.Wait()
	if res.panicErr != nil {
		defer panic(res.panicErr)
	}
	if res.goexit {
		runtime.Goexit()
	}
}

// StartWithCancel executes a function in a new goroutine and allows the caller to cancel it with the [Waiter].
// The caller must call the returned [Waiter].
func StartWithCancel(ctx context.Context, f func(ctx context.Context)) Waiter {
	ctx, cancel := context.WithCancel(ctx)
	wait := Start(ctx, f)
	return waiterFunc(func() {
		cancel()
		wait.Wait()
	})
}

// StartN executes a function with multiple goroutines.
// n must be >= 0. 0 starts no goroutine and f is never called.
// The i parameter is the index of the goroutine (from 0 to n-1).
// If the termination propagation is enabled, and a goroutine panics or calls [runtime.Goexit], the context of all goroutines will be canceled.
// The caller must call the returned [Waiter].
func StartN(ctx context.Context, n int, f func(ctx context.Context, i int)) Waiter {
	if n < 0 {
		panic(fmt.Errorf("n must be >= 0, got %d", n))
	}
	if isTerminationPropagationEnabled(ctx) {
		return startNWithPropagation(ctx, n, f)
	}
	return startNSimple(ctx, n, f)
}

func startNWithPropagation(ctx context.Context, n int, f func(ctx context.Context, i int)) Waiter {
	res := new(startNResult)
	ctx, res.cancel = context.WithCancelCause(ctx)
	res.wg.Add(n)
	for i := range n {
		go func() {
			defer res.wg.Done()
			funcutil.Call(
				func() { f(ctx, i) },
				func(goexit bool, panicErr error) {
					res.mu.Lock()
					if goexit {
						res.cancel(errors.New("goexit"))
						res.goexit = true
					}
					if panicErr != nil {
						res.cancel(panicErr)
						res.panicErrs = append(res.panicErrs, panicErr)
					}
					res.mu.Unlock()
				},
			)
		}()
	}
	return res
}

func startNSimple(ctx context.Context, n int, f func(ctx context.Context, i int)) Waiter {
	wg := new(sync.WaitGroup)
	for i := range n {
		wg.Go(func() { f(ctx, i) })
	}
	return wg
}

type startNResult struct {
	cancel    context.CancelCauseFunc
	wg        sync.WaitGroup
	mu        sync.Mutex
	goexit    bool
	panicErrs []error
}

func (res *startNResult) Wait() {
	res.wg.Wait()
	res.cancel(nil)
	if len(res.panicErrs) > 0 {
		err := res.panicErrs[0]
		if len(res.panicErrs) > 1 {
			err = errors.Join(res.panicErrs...)
		}
		defer panic(err)
	}
	if res.goexit {
		runtime.Goexit()
	}
}

// StartNWithCancel executes a function with multiple goroutines and allows the caller to cancel them with the [Waiter].
// n must be >= 0. 0 starts no goroutine and f is never called.
// The i parameter is the index of the goroutine (from 0 to n-1).
// If the termination propagation is enabled, and a goroutine panics or calls [runtime.Goexit], the context of all goroutines will be canceled.
// The caller must call the returned [Waiter].
func StartNWithCancel(ctx context.Context, n int, f func(ctx context.Context, i int)) Waiter {
	ctx, cancel := context.WithCancel(ctx)
	wait := StartN(ctx, n, f)
	return waiterFunc(func() {
		cancel()
		wait.Wait()
	})
}

// RunN executes a function with multiple goroutines.
// n must be >= 0. 0 starts no goroutine and f is never called.
// The i parameter is the index of the goroutine (from 0 to n-1).
// If the termination propagation is enabled, and a goroutine panics or calls [runtime.Goexit], the context of all goroutines will be canceled.
// It blocks until all goroutines are terminated (see [Waiter.Wait]).
func RunN(ctx context.Context, n int, f func(ctx context.Context, i int)) {
	res := StartN(ctx, n, f)
	res.Wait()
}

// TerminationPropagationEnabled controls whether termination propagation is enabled globally (true by default).
//
// When enabled, abnormal termination ([panic] or [runtime.Goexit]) in goroutines is propagated to the caller.
// If true, the caller of [Waiter.Wait] will experience the same termination as the goroutine (panic or goexit).
// If false, [runtime.Goexit] will simply terminate the goroutine without affecting the caller, and unhandled panics will crash the program.
//
// The default value can be overridden with the GOROUTINE_TERMINATION_PROPAGATION_ENABLED environment variable (true or false).
// It can be overridden for individual goroutines with [WithTerminationPropagation].
var TerminationPropagationEnabled atomic.Bool

const terminationPropagationEnabledEnv = "GOROUTINE_TERMINATION_PROPAGATION_ENABLED"

func init() {
	TerminationPropagationEnabled.Store(initTerminationPropagationEnabled())
}

func initTerminationPropagationEnabled() bool {
	enabled := true
	env, ok := os.LookupEnv(terminationPropagationEnabledEnv)
	if ok {
		var err error
		enabled, err = strconv.ParseBool(env)
		if err != nil {
			panic(fmt.Errorf("parse env var %s: %w", terminationPropagationEnabledEnv, err))
		}
	}
	return enabled
}

type terminationPropagationContextKey struct{}

// WithTerminationPropagation configures termination propagation for goroutines started with the given [context.Context].
func WithTerminationPropagation(ctx context.Context, enabled bool) context.Context {
	return context.WithValue(ctx, terminationPropagationContextKey{}, enabled)
}

func isTerminationPropagationEnabled(ctx context.Context) bool {
	v, ok := ctx.Value(terminationPropagationContextKey{}).(bool)
	if ok {
		return v
	}
	return TerminationPropagationEnabled.Load()
}
