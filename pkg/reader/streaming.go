package reader

// ChunkProcessor processes a batch of census records. Returning an error stops
// further batches. A processor that retains the slice must copy it, because the
// backing array is reused for the next batch.
type ChunkProcessor func(chunk []CensusRecord) error

// StreamOptions configures chunked census streaming.
type StreamOptions struct {
	CSVOptions

	// ChunkSize is the number of records per callback. Values <= 0 use 100000.
	ChunkSize int

	// Workers is retained for source compatibility; parallelism is chosen by
	// StreamCensus from the file size and available CPUs.
	Workers int
}

// StreamCensusChunked reads a census CSV and calls processFn with batches of
// up to ChunkSize records. It returns the number of records passed to
// processFn and the first error from parsing or from processFn.
//
// For row-by-row processing, use StreamCensus instead.
func StreamCensusChunked(filepath string, opts StreamOptions, processFn ChunkProcessor) (int, error) {
	chunkSize := opts.ChunkSize
	if chunkSize <= 0 {
		chunkSize = 100000
	}

	chunk := make([]CensusRecord, 0, min(chunkSize, 1024))
	count := 0
	var processErr error

	err := StreamCensus(filepath, opts.CSVOptions, func(r CensusRecord) {
		if processErr != nil {
			return
		}
		chunk = append(chunk, r)
		count++
		if len(chunk) >= chunkSize {
			if err := processFn(chunk); err != nil {
				processErr = err
				return
			}
			chunk = chunk[:0]
		}
	})
	if processErr != nil {
		return count, processErr
	}
	if err != nil {
		return count, err
	}
	if len(chunk) > 0 {
		if err := processFn(chunk); err != nil {
			return count, err
		}
	}
	return count, nil
}
