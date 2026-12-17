package reader

import (
	"context"
	"errors"
	"io"
)

// ErrNilCallback is returned by the context-aware streaming helpers when the
// caller supplies a nil callback.
var ErrNilCallback = errors.New("reader: nil callback")

// StreamCensusContext streams census records, stopping when ctx is cancelled
// or fn returns an error. The underlying StreamCensus parse may read the rest
// of the file, but no further callbacks are invoked after cancellation.
func StreamCensusContext(ctx context.Context, filepath string, opts CSVOptions, fn func(CensusRecord) error) error {
	if ctx == nil {
		ctx = context.Background()
	}
	if fn == nil {
		return ErrNilCallback
	}
	if err := ctx.Err(); err != nil {
		return err
	}

	var stopped error
	err := StreamCensus(filepath, opts, func(r CensusRecord) {
		if stopped != nil {
			return
		}
		if err := ctx.Err(); err != nil {
			stopped = err
			return
		}
		if err := fn(r); err != nil {
			stopped = err
		}
	})
	if stopped != nil {
		return stopped
	}
	return err
}

// StreamCensusFromReaderContext is the io.Reader counterpart of
// StreamCensusContext.
func StreamCensusFromReaderContext(ctx context.Context, r io.Reader, opts CSVOptions, fn func(CensusRecord) error) error {
	if ctx == nil {
		ctx = context.Background()
	}
	if fn == nil {
		return ErrNilCallback
	}
	if err := ctx.Err(); err != nil {
		return err
	}

	var stopped error
	err := StreamCensusFromReader(r, opts, func(rec CensusRecord) {
		if stopped != nil {
			return
		}
		if err := ctx.Err(); err != nil {
			stopped = err
			return
		}
		if err := fn(rec); err != nil {
			stopped = err
		}
	})
	if stopped != nil {
		return stopped
	}
	return err
}
