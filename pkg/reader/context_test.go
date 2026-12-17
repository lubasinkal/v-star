package reader

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
)

func TestStreamCensusContext_Cancel(t *testing.T) {
	lines := []string{"age,sex,policy_type,sum_assured,term"}
	for range 50 {
		lines = append(lines, "30,M,term,100000,20")
	}
	path := writeTestCSV(t, lines)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	calls := 0
	err := StreamCensusContext(ctx, path, CSVOptions{Header: true}, func(CensusRecord) error {
		calls++
		if calls == 2 {
			cancel()
		}
		return nil
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want context.Canceled", err)
	}
	if calls != 2 {
		t.Errorf("calls = %d, want 2", calls)
	}
}

func TestStreamCensusContext_CallbackError(t *testing.T) {
	path := writeTestCSV(t, []string{
		"age,sex,policy_type,sum_assured,term",
		"30,M,term,100000,20",
	})
	want := errors.New("stop")
	err := StreamCensusContext(context.Background(), path, CSVOptions{Header: true}, func(CensusRecord) error {
		return want
	})
	if !errors.Is(err, want) {
		t.Errorf("err = %v, want %v", err, want)
	}
}

func TestStreamCensusContext_PreCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	calls := 0
	err := StreamCensusContext(ctx, "/does/not/exist.csv", CSVOptions{}, func(CensusRecord) error {
		calls++
		return nil
	})
	if !errors.Is(err, context.Canceled) || calls != 0 {
		t.Errorf("err = %v, calls = %d; want cancellation before I/O", err, calls)
	}
}

func TestStreamCensusContext_NilCallback(t *testing.T) {
	if err := StreamCensusContext(context.Background(), "x", CSVOptions{}, nil); !errors.Is(err, ErrNilCallback) {
		t.Errorf("err = %v, want ErrNilCallback", err)
	}
}

func TestStreamCensusFromReaderContext(t *testing.T) {
	const input = "age,sex,policy_type,sum_assured,term\n30,M,term,100000,20\n"
	var ages []int
	err := StreamCensusFromReaderContext(context.Background(), strings.NewReader(input),
		CSVOptions{Header: true}, func(r CensusRecord) error {
			ages = append(ages, r.Age)
			return nil
		})
	if err != nil {
		t.Fatal(err)
	}
	if fmt.Sprint(ages) != "[30]" {
		t.Errorf("ages = %v, want [30]", ages)
	}
}
