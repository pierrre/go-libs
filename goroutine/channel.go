package goroutine

import (
	"context"

	"github.com/pierrre/go-libs/chansutil"
)

// Channel processes the values of an input channel with concurrent workers, and returns an output channel of the results.
// The output values are unordered.
// For an ordered version, see [ChannelOrdered].
// The workers parameter is enforced to be at minimum 1.
//
// The caller must close the input channel to stop the processing.
// The output channel is closed when there is nothing left to process.
// The caller must call the returned [Waiter] in order to wait for every resource (goroutine) to be released, and forward the exit status (panic or [runtime.Goexit]).
// If the caller stops receiving from the output channel, the [Waiter] stops the processing and discards the remaining output values.
//
// If the [context.Context] is canceled, the processing stops as soon as possible.
// Values already sent to the workers may still be processed, but at most one may still be sent to the output channel concurrently with the cancellation.
// Values not yet received from the input channel remain available to the caller, except at most one that is received concurrently with the cancellation.
func Channel[In, Out any](ctx context.Context, in <-chan In, workers int, f func(context.Context, In) Out) (out <-chan Out, w Waiter) {
	return channel(ctx, in, workers, f, Iter)
}

// ChannelOrdered is like [Channel] but it preserves the order of the values.
// The workers parameter is enforced to be at minimum 1.
func ChannelOrdered[In, Out any](ctx context.Context, in <-chan In, workers int, f func(context.Context, In) Out) (out <-chan Out, w Waiter) {
	return channel(ctx, in, workers, f, IterOrdered)
}

func channel[In, Out any](ctx context.Context, in <-chan In, workers int, f func(context.Context, In) Out, iterFn iterFunc[In, Out]) (out <-chan Out, w Waiter) {
	outCh := make(chan Out)
	w = StartWithCancel(ctx, func(ctx context.Context) {
		defer close(outCh) // Notify the consumer that there are no more values.
		// Send the results from the workers to the consumer.
		// The error is the context cause, which is not an error here.
		_ = chansutil.CollectTo(ctx, iterFn(ctx, chansutil.Iter(ctx, in), workers, f), outCh)
	})
	return outCh, w
}
