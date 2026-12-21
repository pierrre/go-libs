package bytesutil_test

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"testing"

	"github.com/pierrre/assert"
	. "github.com/pierrre/go-libs/bytesutil"
)

func ExampleWriter() {
	var w Writer
	w.Append([]byte("a"))
	w.AppendString("b")
	w.AppendByte('c')
	w.AppendRune('d')
	fmt.Println(w.String())
	// Output: abcd
}

func TestWriterAppend(t *testing.T) {
	var w Writer
	w.Append([]byte("abc"))
	assert.BytesEqual(t, w, []byte("abc"))
}

func BenchmarkWriterAppend(b *testing.B) {
	var w Writer
	for b.Loop() {
		w.Append([]byte("abc"))
		w.Reset()
	}
}

func TestWriterWrite(t *testing.T) {
	var w Writer
	n, err := w.Write([]byte("abc"))
	assert.NoError(t, err)
	assert.Equal(t, n, 3)
	assert.BytesEqual(t, w, []byte("abc"))
}

func BenchmarkWriterWrite(b *testing.B) {
	var w Writer
	for b.Loop() {
		_, _ = w.Write([]byte("abc"))
		w.Reset()
	}
}

func TestWriterAppendString(t *testing.T) {
	var w Writer
	w.AppendString("abc")
	assert.BytesEqual(t, w, []byte("abc"))
}

func BenchmarkWriterAppendString(b *testing.B) {
	var w Writer
	for b.Loop() {
		w.AppendString("abc")
		w.Reset()
	}
}

func TestWriterWriteString(t *testing.T) {
	var w Writer
	n, err := w.WriteString("abc")
	assert.NoError(t, err)
	assert.Equal(t, n, 3)
	assert.BytesEqual(t, w, []byte("abc"))
}

func BenchmarkWriterWriteString(b *testing.B) {
	var w Writer
	for b.Loop() {
		_, _ = w.WriteString("abc")
		w.Reset()
	}
}

func TestWriterAppendByte(t *testing.T) {
	var w Writer
	w.AppendByte('a')
	assert.BytesEqual(t, w, []byte("a"))
}

func BenchmarkWriterAppendByte(b *testing.B) {
	var w Writer
	for b.Loop() {
		w.AppendByte('a')
		w.Reset()
	}
}

func TestWriterWriteByte(t *testing.T) {
	var w Writer
	err := w.WriteByte('a')
	assert.NoError(t, err)
	assert.BytesEqual(t, w, []byte("a"))
}

func BenchmarkWriterWriteByte(b *testing.B) {
	var w Writer
	for b.Loop() {
		_ = w.WriteByte('a')
		w.Reset()
	}
}

func TestWriterAppendRune(t *testing.T) {
	var w Writer
	w.AppendRune('é')
	assert.BytesEqual(t, w, []byte("é"))
}

func TestWriterAppendRuneNegative(t *testing.T) {
	var w Writer
	w.AppendRune(-1)
	assert.BytesEqual(t, w, []byte("\uFFFD"))
}

func BenchmarkWriterAppendRune(b *testing.B) {
	var w Writer
	for b.Loop() {
		w.AppendRune('é')
		w.Reset()
	}
}

func TestWriterWriteRuneSimple(t *testing.T) {
	var w Writer
	n, err := w.WriteRune('a')
	assert.NoError(t, err)
	assert.Equal(t, n, 1)
	assert.BytesEqual(t, w, []byte("a"))
}

func TestWriterWriteRuneMulti(t *testing.T) {
	var w Writer
	n, err := w.WriteRune('é')
	assert.NoError(t, err)
	assert.Equal(t, n, 2)
	assert.BytesEqual(t, w, []byte("é"))
}

func TestWriterWriteRuneNegative(t *testing.T) {
	var w Writer
	n, err := w.WriteRune(-1)
	assert.NoError(t, err)
	assert.Equal(t, n, 3)
	assert.BytesEqual(t, w, []byte("\uFFFD"))
}

func BenchmarkWriterWriteRuneSimple(b *testing.B) {
	var w Writer
	for b.Loop() {
		_, _ = w.WriteRune('a')
		w.Reset()
	}
}

func BenchmarkWriterWriteRuneMulti(b *testing.B) {
	var w Writer
	for b.Loop() {
		_, _ = w.WriteRune('é')
		w.Reset()
	}
}

func TestWriterReadFrom(t *testing.T) {
	var w Writer
	n, err := w.ReadFrom(bytes.NewReader([]byte("abc")))
	assert.NoError(t, err)
	assert.Equal(t, n, 3)
	assert.BytesEqual(t, w, []byte("abc"))
}

func TestWriterReadFromError(t *testing.T) {
	var w Writer
	r := readerFunc(func(p []byte) (n int, err error) {
		return 0, errors.New("error")
	})
	n, err := w.ReadFrom(r)
	assert.Error(t, err)
	assert.Equal(t, n, 0)
	assert.SliceEmpty(t, w)
}

func TestWriterReadFromDataAndEOF(t *testing.T) {
	var w Writer
	r := readerFunc(func(p []byte) (n int, err error) {
		return copy(p, "ab"), io.EOF
	})
	n, err := w.ReadFrom(r)
	assert.NoError(t, err)
	assert.Equal(t, n, 2)
	assert.BytesEqual(t, w, []byte("ab"))
}

func TestWriterReadFromDataAndError(t *testing.T) {
	var w Writer
	r := readerFunc(func(p []byte) (n int, err error) {
		return copy(p, "ab"), errors.New("error")
	})
	n, err := w.ReadFrom(r)
	assert.Error(t, err)
	assert.Equal(t, n, 2)
	assert.BytesEqual(t, w, []byte("ab"))
}

func TestWriterReadFromErrorAfterData(t *testing.T) {
	var w Writer
	i := 0
	r := readerFunc(func(p []byte) (n int, err error) {
		i++
		if i == 1 {
			return copy(p, "a"), nil
		}
		return copy(p, "b"), errors.New("error")
	})
	n, err := w.ReadFrom(r)
	assert.Error(t, err)
	assert.Equal(t, n, 2)
	assert.BytesEqual(t, w, []byte("ab"))
}

func TestWriterReadFromPanicNegative(t *testing.T) {
	var w Writer
	r := readerFunc(func(p []byte) (n int, err error) {
		return -1, nil
	})
	assert.Panics(t, func() {
		_, _ = w.ReadFrom(r)
	})
	assert.SliceEmpty(t, w)
}

type readerFunc func(p []byte) (n int, err error)

func (f readerFunc) Read(p []byte) (n int, err error) {
	return f(p)
}

type writerToFunc func(w io.Writer) (n int64, err error)

func (f writerToFunc) WriteTo(w io.Writer) (n int64, err error) {
	return f(w)
}

func (f writerToFunc) Read(p []byte) (n int, err error) {
	return 0, errors.New("bytesutil: Read must not be called when WriteTo is available")
}

func TestWriterReadFromWriterTo(t *testing.T) {
	var w Writer
	r := writerToFunc(func(w io.Writer) (n int64, err error) {
		m, err := w.Write([]byte("ab"))
		return int64(m), err
	})
	n, err := w.ReadFrom(r)
	assert.NoError(t, err)
	assert.Equal(t, n, 2)
	assert.BytesEqual(t, w, []byte("ab"))
}

func TestWriterReadFromWriterToEOF(t *testing.T) {
	var w Writer
	r := writerToFunc(func(w io.Writer) (n int64, err error) {
		m, _ := w.Write([]byte("ab"))
		// io.Copy returns a WriteTo error as-is, and so does ReadFrom: io.EOF must not be converted to nil.
		return int64(m), io.EOF
	})
	n, err := w.ReadFrom(r)
	assert.ErrorIs(t, err, io.EOF)
	assert.Equal(t, n, 2)
	assert.BytesEqual(t, w, []byte("ab"))
}

func BenchmarkWriterReadFrom(b *testing.B) {
	var w Writer
	r := bytes.NewReader([]byte("abc"))
	for b.Loop() {
		_, _ = w.ReadFrom(r)
		w.Reset()
		_, _ = r.Seek(0, io.SeekStart)
	}
}

var writerReadFromSink Writer

func BenchmarkWriterReadFromFresh(b *testing.B) {
	r := bytes.NewReader([]byte(testWriterPoolData))
	for b.Loop() {
		var w Writer
		_, _ = w.ReadFrom(r)
		writerReadFromSink = w
		_, _ = r.Seek(0, io.SeekStart)
	}
}

func TestWriterReset(t *testing.T) {
	w := Writer("abc")
	w.Reset()
	assert.SliceEmpty(t, w)
	assert.BytesEqual(t, w[:cap(w)], []byte("abc"))
}

func TestWriterClear(t *testing.T) {
	w := Writer("abc")
	w.Clear()
	assert.SliceEmpty(t, w)
	assert.SliceEqual(t, w[:cap(w)], make([]byte, 3))
}

func TestWriterTruncate(t *testing.T) {
	w := Writer("abcde")
	w.Truncate(3)
	assert.BytesEqual(t, w, []byte("abc"))
	assert.BytesEqual(t, w[3:cap(w)], []byte("de"))
	w.Truncate(0)
	assert.SliceEmpty(t, w)
}

func TestWriterTruncatePanicNegative(t *testing.T) {
	var w Writer
	assert.Panics(t, func() {
		w.Truncate(-1)
	})
}

func TestWriterTruncatePanicTooLarge(t *testing.T) {
	w := Writer("abc")
	assert.Panics(t, func() {
		w.Truncate(4)
	})
}

func BenchmarkWriterTruncate(b *testing.B) {
	var w Writer
	for b.Loop() {
		w.Append([]byte("abc"))
		w.Truncate(2)
	}
}

func TestWriterGrow(t *testing.T) {
	var w Writer
	w.Grow(3)
	assert.GreaterOrEqual(t, cap(w), 3)
}

func TestWriterGrowPanicNegative(t *testing.T) {
	var w Writer
	assert.Panics(t, func() {
		w.Grow(-1)
	})
}

func TestWriterLen(t *testing.T) {
	w := Writer("abc")
	assert.Equal(t, w.Len(), 3)
}

func TestWriterCap(t *testing.T) {
	w := Writer("abc")
	assert.Equal(t, w.Cap(), 3)
}

func TestWriterAvailable(t *testing.T) {
	w := Writer(make([]byte, 1, 3))
	assert.Equal(t, w.Available(), 2)
}

func TestWriterAvailableBuffer(t *testing.T) {
	w := Writer(make([]byte, 1, 3))
	buf := w.AvailableBuffer()
	assert.SliceEmpty(t, buf)
	assert.Equal(t, cap(buf), 2)
}

func TestWriterBytes(t *testing.T) {
	w := Writer("abc")
	b := w.Bytes()
	assert.SliceEqual(t, b, []byte("abc"))
	assert.Equal(t, &b[0], &w[0])
}

func TestWriterClone(t *testing.T) {
	w := Writer("abc")
	clone := w.Clone()
	assert.SliceEqual(t, clone, []byte("abc"))
	assert.NotEqual(t, &clone[0], &w[0])
}

func TestWriterCloneNil(t *testing.T) {
	var w Writer
	clone := w.Clone()
	assert.SliceNil(t, clone)
}

func TestWriterString(t *testing.T) {
	w := Writer("abc")
	s := w.String()
	assert.Equal(t, s, "abc")
}
