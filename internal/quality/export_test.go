package quality

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/wyw14/cry-154/internal/model"
)

// recordingCommitWriter records every write and tracks whether Commit/Abort ran.
//
// failOnNthWrite causes the Nth (1-indexed) Write call to return writeErr
// instead of writing. This lets a test make exactly the final trailer write
// performed by gzip.Writer.Close fail, simulating a full disk.
type recordingCommitWriter struct {
	written        bytes.Buffer
	committed      bool
	aborted        bool
	failOnNthWrite int
	writeCalls     int
	writeErr       error
}

func (w *recordingCommitWriter) Write(payload []byte) (int, error) {
	w.writeCalls++
	if w.failOnNthWrite > 0 && w.writeCalls == w.failOnNthWrite {
		return 0, w.writeErr
	}
	return w.written.Write(payload)
}

func (w *recordingCommitWriter) Commit() error {
	w.committed = true
	return nil
}

func (w *recordingCommitWriter) Abort() error {
	w.aborted = true
	return nil
}

func sampleSegment(runID model.ID) model.QualitySegment {
	return model.QualitySegment{
		ID:          model.NewID(),
		RunID:       runID,
		RollID:      "roll-1",
		StartMeter:  0,
		EndMeter:    10,
		Grade:       "A",
		Defects:     []string{"stain"},
		EvaluatedAt: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
	}
}

// countGzipWrites determines how many Write calls gzip produces for a single
// encoded segment, so a test can target the trailer flush on Close precisely.
func countGzipWrites(t *testing.T) int {
	t.Helper()
	var recorder recordingCommitWriter
	compressor := gzip.NewWriter(&recorder)
	if err := json.NewEncoder(compressor).Encode(sampleSegment("probe")); err != nil {
		t.Fatalf("reference encode: %v", err)
	}
	if err := compressor.Close(); err != nil {
		t.Fatalf("reference close: %v", err)
	}
	return recorder.writeCalls
}

// TestWriteAbortOnCompressorCloseError is the regression test for the bug where
// compressor.Close() on the success path ignored its error. When the underlying
// writer fails during the gzip trailer flush (full disk), Write must surface the
// error and abort instead of committing a truncated file that decompresses to an
// unexpected EOF.
func TestWriteAbortOnCompressorCloseError(t *testing.T) {
	state := NewState()
	runID := model.ID("run-1")
	state.Add(sampleSegment(runID))

	// The final Write call from gzip is the trailer flush emitted by Close.
	target := &recordingCommitWriter{
		failOnNthWrite: countGzipWrites(t),
		writeErr:       errors.New("write /path/to/export.tmp: no space left on device"),
	}

	err := NewExporter(state).Write(runID, target)
	if err == nil {
		t.Fatal("expected Write to return an error when the compressor trailer flush fails, got nil")
	}
	if !errors.Is(err, target.writeErr) {
		t.Fatalf("expected Write to surface the disk-full error, got %v", err)
	}
	if target.committed {
		t.Fatal("expected target to be aborted, not committed, when compressor close fails")
	}
	if !target.aborted {
		t.Fatal("expected target.Abort() to be called when compressor close fails")
	}
}

// TestWriteCommitsOnSuccess confirms the happy path still commits and produces a
// gzip stream that round-trips through a reader.
func TestWriteCommitsOnSuccess(t *testing.T) {
	state := NewState()
	runID := model.ID("run-2")
	segment := sampleSegment(runID)
	state.Add(segment)

	target := &recordingCommitWriter{}
	if err := NewExporter(state).Write(runID, target); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !target.committed {
		t.Fatal("expected target to be committed on success")
	}
	if target.aborted {
		t.Fatal("expected target.Abort() to NOT be called on success")
	}
	reader, err := gzip.NewReader(bytes.NewReader(target.written.Bytes()))
	if err != nil {
		t.Fatalf("gzip reader: %v", err)
	}
	defer reader.Close()
	var decoded model.QualitySegment
	if err := json.NewDecoder(reader).Decode(&decoded); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if decoded.Grade != segment.Grade {
		t.Fatalf("expected grade %q, got %q", segment.Grade, decoded.Grade)
	}
}

// TestWriteAbortOnEncodeError ensures the encode-error path still aborts.
func TestWriteAbortOnEncodeError(t *testing.T) {
	state := NewState()
	runID := model.ID("run-3")
	state.Add(sampleSegment(runID))

	// A writer that always errors on Write makes json.Encoder.Encode fail.
	target := &recordingCommitWriter{failOnNthWrite: 1, writeErr: errors.New("boom")}

	err := NewExporter(state).Write(runID, target)
	if err == nil {
		t.Fatal("expected Write to return an error when encode fails")
	}
	if target.committed {
		t.Fatal("expected target to be aborted, not committed, on encode error")
	}
}

// TestFileCommitWriterAbortRemovesTemp verifies the file-backed writer cleans up
// its temp file on abort, which is the path the fix relies on for a failed close.
func TestFileCommitWriterAbortRemovesTemp(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "export.json.gz")
	writer, err := OpenFileCommitWriter(path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	if _, err := writer.Write([]byte("partial")); err != nil {
		t.Fatalf("write: %v", err)
	}
	if err := writer.Abort(); err != nil {
		t.Fatalf("abort: %v", err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("expected final path to not exist after abort, got err=%v", err)
	}
	if _, err := os.Stat(path + ".tmp"); !os.IsNotExist(err) {
		t.Fatalf("expected temp file to not exist after abort, got err=%v", err)
	}
}
