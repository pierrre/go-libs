// Package chansutil provides utility functions for working with channels.
package chansutil

import (
	"context"
	"iter"
)

// Iter returns a [iter.Seq] for a channel.
// It stops reading from the channel if the context is canceled, or if the consumer stops iterating.
// The values not yet read remain available to the caller, except at most one that is read concurrently with the cancellation.
func Iter[E any](ctx context.Context, ch <-chan E) iter.Seq[E] {
	return func(yield func(E) bool) {
		for ctx.Err() == nil { // Check the context before receiving a value, otherwise the select randomly picks a case when both are ready.
			select {
			case e, ok := <-ch: // Receive a value from the channel.
				if !ok { // The channel is closed.
					return
				}
				if !yield(e) { // Send the value to the consumer.
					return // The consumer stopped, so the remaining values stay in the channel.
				}
			case <-ctx.Done(): // Stop if the context is canceled while waiting for a value.
				return
			}
		}
	}
}

// CollectTo collects elements from an [iter.Seq] and sends them to a channel.
// If the context is cancelled, it stops collecting and returns the context error.
func CollectTo[E any](ctx context.Context, it iter.Seq[E], ch chan<- E) error {
	done := ctx.Done()
	var err error
	it(func(e E) bool {
		select {
		case ch <- e:
		case <-done:
		}
		select {
		case <-done:
			err = context.Cause(ctx)
			return false
		default:
		}
		return true
	})
	return err //nolint:wrapcheck // We want to return the original context error.
}
