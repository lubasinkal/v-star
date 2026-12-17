package writer

import "io"

// Record is a valuation record with both json and csv struct tags.
type Record struct {
	Sex          string  `json:"sex" csv:"sex"`
	PolicyType   string  `json:"policy_type" csv:"policy_type"`
	Age          int     `json:"age" csv:"age"`
	SumAssured   float64 `json:"sum_assured" csv:"sum_assured"`
	Term         int     `json:"term" csv:"term"`
	PresentValue float64 `json:"present_value" csv:"present_value"`
}

// JSONRecord and CSVRecord are type aliases for backward compatibility.
type JSONRecord = Record
type CSVRecord = Record

// RecordWriter is the consumer-facing interface for record sinks. Functions
// that only need to write records should accept this small interface.
type RecordWriter interface {
	WriteRecord(Record) error
	Close() error
}

// StreamWriter is the concrete type returned by NewRecordWriter. It delegates
// to a JSON or CSV writer chosen at runtime.
type StreamWriter struct {
	writeRecordFn func(Record) error
	closeFn       func() error
}

// WriteRecord writes one record to the configured format.
func (w *StreamWriter) WriteRecord(r Record) error { return w.writeRecordFn(r) }

// Close finalises the output stream.
func (w *StreamWriter) Close() error { return w.closeFn() }

// NewRecordWriter creates a StreamWriter for the given format.
// Supported formats: "json", "csv"; unknown formats use JSON.
func NewRecordWriter(w io.Writer, format string) *StreamWriter {
	switch format {
	case "csv":
		cw := NewCSVWriter(w)
		return &StreamWriter{writeRecordFn: cw.WriteRecord, closeFn: cw.Close}
	default:
		jw := NewJSONWriter(w)
		return &StreamWriter{writeRecordFn: jw.WriteRecord, closeFn: jw.Close}
	}
}

var _ RecordWriter = (*StreamWriter)(nil)
