package reader

import (
	"bufio"
	"bytes"
	"io"
	"os"
	"runtime"
	"slices"
	"strings"
	"sync"
	"unsafe"
)

var bufferPool = sync.Pool{
	New: func() any {
		buf := make([]byte, 64*1024)
		return &buf
	},
}

// CSVOptions configures CSV reading behavior.
type CSVOptions struct {
	OnParseError func(lineNum int, err error)
	Limit        int
	Header       bool
	Delimiter    byte
}

// parseStats tracks CSV parsing statistics.
type parseStats struct {
	rowsRead    int
	rowsSkipped int
}

// csvJob represents a byte-range chunk to process in parallel.
type csvJob struct {
	id    int
	start int64
	end   int64
	limit int  // max bytes to process from the buffer (excludes overlap)
	last  bool // final chunk: a trailing line need not end with a newline
}

// openCSV opens a file, detects the header, and returns file metadata.
// Returns: file, headerOffset, dataSize, delimiter, error.
func openCSV(filepath string, opts CSVOptions) (*os.File, int64, int64, byte, error) {
	delimiter := opts.Delimiter
	if delimiter == 0 {
		delimiter = ','
	}

	f, err := os.Open(filepath)
	if err != nil {
		return nil, 0, 0, 0, err
	}

	info, err := f.Stat()
	if err != nil {
		f.Close()
		return nil, 0, 0, 0, err
	}

	fileSize := info.Size()
	headerOffset := int64(0)

	if opts.Header {
		scanner := bufio.NewScanner(f)
		scanner.Buffer(make([]byte, 1024*1024), 1024*1024)
		if scanner.Scan() {
			headerOffset = int64(len(scanner.Bytes())) + 1
		}
	}

	dataSize := fileSize - headerOffset
	return f, headerOffset, dataSize, delimiter, nil
}

// buildChunks creates the parallel job chunks for a file.
// Each chunk includes overlap for line boundary detection.
// The limit field indicates how many bytes to process (excludes the overlap region).
func buildChunks(headerOffset, dataSize int64, numWorkers int) []csvJob {
	chunkSizeBytes := dataSize / int64(numWorkers)
	overlap := int64(8192)
	fileSize := headerOffset + dataSize

	jobs := make([]csvJob, numWorkers)
	for w := range numWorkers {
		start := headerOffset + int64(w)*chunkSizeBytes
		end := start + chunkSizeBytes
		limit := int(chunkSizeBytes)
		if w < numWorkers-1 {
			end = min(end+overlap, fileSize)
		} else {
			// Last chunk: extend to file end and process all remaining bytes
			end = fileSize
			limit = int(dataSize - int64(w)*chunkSizeBytes)
		}
		jobs[w] = csvJob{id: w, start: start, end: end, limit: limit, last: w == numWorkers-1}
	}
	return jobs
}

// processChunk reads a byte range from the file and calls lineHandler for each
// complete line that starts in this chunk. j.limit is the byte boundary; the
// overlap in j.end lets a line straddling the boundary be parsed whole.
func processChunk(f *os.File, j csvJob, headerOffset int64, lineHandler func(line []byte)) error {
	bufSize := int(j.end - j.start)
	bufPtr := bufferPool.Get().(*[]byte)
	if cap(*bufPtr) < bufSize {
		*bufPtr = make([]byte, bufSize)
	}
	defer bufferPool.Put(bufPtr)
	buf := (*bufPtr)[:bufSize]
	n, err := f.ReadAt(buf, j.start)
	if err != nil && err != io.EOF {
		return err
	}
	buf = buf[:n]
	originalEnd := min(j.limit, len(buf))

	// A chunk normally starts mid-line and must skip to the next newline.
	// If the preceding byte is a newline (or this is the first data chunk),
	// buf[0] is a real line start and must not be skipped.
	startsLine := j.start == headerOffset
	if !startsLine && j.start > 0 {
		var prev [1]byte
		if _, err := f.ReadAt(prev[:], j.start-1); err == nil && prev[0] == '\n' {
			startsLine = true
		}
	}
	offset := 0
	if !startsLine && len(buf) > 0 {
		if i := bytes.IndexByte(buf, '\n'); i >= 0 {
			offset = i + 1
		}
	}

	processedBytes := offset
	for processedBytes < originalEnd && processedBytes < len(buf) {
		i := bytes.IndexByte(buf[processedBytes:], '\n')
		if i < 0 {
			break
		}
		line := buf[processedBytes : processedBytes+i]
		processedBytes += i + 1
		emitLine(line, lineHandler)
	}

	// The last chunk may end without a trailing newline.
	if j.last && processedBytes < originalEnd && processedBytes < len(buf) {
		emitLine(buf[processedBytes:originalEnd], lineHandler)
	}
	return nil
}

func emitLine(line []byte, lineHandler func(line []byte)) {
	if len(line) > 0 && line[len(line)-1] == '\r' {
		line = line[:len(line)-1]
	}
	if len(line) > 0 {
		lineHandler(line)
	}
}

// StreamCSV reads any CSV file and calls fn for each row with parsed string fields.
// This is a generic reader — use it when your CSV doesn't follow the census column layout.
// For actuarial census CSVs (age,sex,policy_type,sum_assured,term), use StreamCensus instead.
// Uses parallel processing for files larger than ~10 MB.
// Note: Allocates strings per field. For zero-allocation, use StreamCSVRaw.
func StreamCSV(filepath string, opts CSVOptions, fn func(fields []string)) error {
	f, headerOffset, dataSize, delimiter, err := openCSV(filepath, opts)
	if err != nil {
		return err
	}
	defer f.Close()

	if dataSize <= 0 {
		return nil
	}

	chunkThreshold := int64(opts.Limit)
	if chunkThreshold <= 0 {
		chunkThreshold = 100000
	}

	if dataSize < chunkThreshold*100 {
		return streamCSVSequentialStr(f, opts, headerOffset, delimiter, fn)
	}

	numWorkers := max(runtime.NumCPU(), 1)
	chunkSizeBytes := dataSize / int64(numWorkers)
	jobs := buildChunks(headerOffset, dataSize, numWorkers)

	batches := make([][][]string, numWorkers)
	var wg sync.WaitGroup
	var mu sync.Mutex
	var firstErr error

	for w := range numWorkers {
		wg.Add(1)
		go func(j csvJob) {
			defer wg.Done()

			estLines := max(int(chunkSizeBytes)/50, 1024)
			batch := make([][]string, 0, estLines)

			err := processChunk(f, j, headerOffset, func(line []byte) {
				fields := parseFields(line, delimiter)
				// The line points into a pooled buffer that is released when
				// the worker finishes, so clone each field before callbacks run.
				for i := range fields {
					fields[i] = strings.Clone(fields[i])
				}
				batch = append(batch, fields)
			})
			if err != nil {
				mu.Lock()
				if firstErr == nil {
					firstErr = err
				}
				mu.Unlock()
				return
			}
			batches[j.id] = batch
		}(jobs[w])
	}

	wg.Wait()

	if firstErr != nil {
		return firstErr
	}

	count := 0
	limit := opts.Limit
	for _, batch := range batches {
		for _, fields := range batch {
			if limit > 0 && count >= limit {
				return nil
			}
			fn(fields)
			count++
		}
	}
	return nil
}

// StreamCSVRaw reads any CSV file and calls fn with raw byte slices for maximum performance.
// This avoids string allocations — the caller is responsible for copying byte slices if
// they need to outlive the callback. For most use cases, StreamCSV or StreamCensus is sufficient.
func StreamCSVRaw(filepath string, opts CSVOptions, fn func(fields [][]byte)) error {
	f, headerOffset, dataSize, delimiter, err := openCSV(filepath, opts)
	if err != nil {
		return err
	}
	defer f.Close()

	if dataSize <= 0 {
		return nil
	}

	chunkThreshold := int64(opts.Limit)
	if chunkThreshold <= 0 {
		chunkThreshold = 100000
	}

	if dataSize < chunkThreshold*100 {
		return streamCSVSequentialRaw(f, opts, headerOffset, delimiter, fn)
	}

	numWorkers := max(runtime.NumCPU(), 1)
	chunkSizeBytes := dataSize / int64(numWorkers)
	jobs := buildChunks(headerOffset, dataSize, numWorkers)

	batches := make([][][][]byte, numWorkers)
	var wg sync.WaitGroup
	var mu sync.Mutex
	var firstErr error

	for w := range numWorkers {
		wg.Add(1)
		go func(j csvJob) {
			defer wg.Done()

			estLines := max(int(chunkSizeBytes)/50, 1024)
			batch := make([][][]byte, 0, estLines)

			err := processChunk(f, j, headerOffset, func(line []byte) {
				fields := parseFields(line, delimiter)
				raw := make([][]byte, len(fields))
				for i := range fields {
					raw[i] = []byte(fields[i]) // copy: pooled buffer is released
				}
				batch = append(batch, raw)
			})
			if err != nil {
				mu.Lock()
				if firstErr == nil {
					firstErr = err
				}
				mu.Unlock()
				return
			}
			batches[j.id] = batch
		}(jobs[w])
	}

	wg.Wait()

	if firstErr != nil {
		return firstErr
	}

	count := 0
	limit := opts.Limit
	for _, batch := range batches {
		for _, fields := range batch {
			if limit > 0 && count >= limit {
				return nil
			}
			fn(fields)
			count++
		}
	}
	return nil
}

func streamCSVSequentialStr(f *os.File, opts CSVOptions, headerOffset int64, delimiter byte, fn func(fields []string)) error {
	if headerOffset > 0 {
		_, err := f.Seek(headerOffset, io.SeekStart)
		if err != nil {
			return err
		}
	}

	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 64*1024*1024), 64*1024*1024)

	count := 0
	limit := opts.Limit

	for scanner.Scan() {
		if limit > 0 && count >= limit {
			break
		}
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}
		if len(line) > 0 && line[len(line)-1] == '\r' {
			line = line[:len(line)-1]
		}
		fields := parseFields(line, delimiter)
		fn(fields)
		count++
	}

	return scanner.Err()
}

func streamCSVSequentialRaw(f *os.File, opts CSVOptions, headerOffset int64, delimiter byte, fn func(fields [][]byte)) error {
	if headerOffset > 0 {
		_, err := f.Seek(headerOffset, io.SeekStart)
		if err != nil {
			return err
		}
	}

	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 64*1024*1024), 64*1024*1024)

	count := 0
	limit := opts.Limit

	for scanner.Scan() {
		if limit > 0 && count >= limit {
			break
		}
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}
		if len(line) > 0 && line[len(line)-1] == '\r' {
			line = line[:len(line)-1]
		}
		fields := parseFields(line, delimiter)
		raw := make([][]byte, len(fields))
		for i := range fields {
			raw[i] = []byte(fields[i])
		}
		fn(raw)
		count++
	}

	return scanner.Err()
}

// parseFields splits a CSV line into fields in a single pass.
// Handles quoted fields (double-quotes). Returns field slices into the original buffer.
// The caller must copy field values if they need to retain them beyond the callback.
func parseFields(line []byte, delimiter byte) []string {
	hasQuotes := slices.Contains(line, '"')
	if !hasQuotes {
		return parseFieldsFast(line, delimiter)
	}
	return parseFieldsQuoted(line, delimiter)
}

// parseFieldsFast handles lines without quotes - single pass
func parseFieldsFast(line []byte, delimiter byte) []string {
	count := 1
	for i := range line {
		if line[i] == delimiter {
			count++
		}
	}

	fields := make([]string, count)
	start := 0
	idx := 0

	for i := range line {
		if line[i] == delimiter {
			fields[idx] = unsafe.String(unsafe.SliceData(line[start:i]), i-start)
			idx++
			start = i + 1
		}
	}
	fields[idx] = unsafe.String(unsafe.SliceData(line[start:]), len(line)-start)

	return fields
}

func parseFieldsRaw(line []byte, delimiter byte) [][]byte {
	count := 1
	for i := range line {
		if line[i] == delimiter {
			count++
		}
	}

	fields := make([][]byte, count)
	start := 0
	idx := 0

	for i := range line {
		if line[i] == delimiter {
			fields[idx] = line[start:i]
			idx++
			start = i + 1
		}
	}
	fields[idx] = line[start:]

	return fields
}

// parseFieldsQuoted handles lines with quoted fields, including escaped quotes ("").
// Standard CSV escaping: a "" inside a quoted field represents a literal quote.
func parseFieldsQuoted(line []byte, delimiter byte) []string {
	count := 0
	inQuotes := false
	for i := 0; i < len(line); i++ {
		if line[i] == '"' {
			if inQuotes && i+1 < len(line) && line[i+1] == '"' {
				i++
			} else {
				inQuotes = !inQuotes
			}
		} else if line[i] == delimiter && !inQuotes {
			count++
		}
	}

	fields := make([]string, count+1)
	start := 0
	idx := 0
	inQuotes = false

	for i := 0; i < len(line); i++ {
		c := line[i]
		if c == '"' {
			if inQuotes && i+1 < len(line) && line[i+1] == '"' {
				i++
			} else {
				inQuotes = !inQuotes
			}
		} else if c == delimiter && !inQuotes {
			fields[idx] = unsafe.String(unsafe.SliceData(line[start:i]), len(line[start:i]))
			idx++
			start = i + 1
		}
	}
	fields[idx] = unsafe.String(unsafe.SliceData(line[start:]), len(line[start:]))

	return fields
}

// GetHeaders reads the header row and returns column names.
// Useful for inspecting column layout before choosing a parsing strategy.
// For census CSVs, StreamCensus auto-detects columns — you typically don't need this.
func GetHeaders(filepath string, delimiter byte) ([]string, error) {
	if delimiter == 0 {
		delimiter = ','
	}
	f, err := os.Open(filepath)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 1024*1024), 1024*1024)
	if !scanner.Scan() {
		return nil, scanner.Err()
	}
	return parseFields(scanner.Bytes(), delimiter), nil
}
