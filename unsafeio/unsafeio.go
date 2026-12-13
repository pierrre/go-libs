// Package unsafeio provides IO operations that use unsafe memory access to avoid allocations.
package unsafeio

import (
	"io"
	"unsafe" //nolint:depguard // The current package is unsafe.
)

// WriteString writes a string to a [io.Writer] without allocating.
// The writer receives the string's bytes without a copy: a writer that retains or modifies them (both violations of the [io.Writer] contract) observes or corrupts the string's bytes.
func WriteString(w io.Writer, s string) (int, error) {
	return w.Write( //nolint:wrapcheck // The error is not wrapped.
		unsafe.Slice(
			unsafe.StringData(s),
			len(s),
		),
	)
}
