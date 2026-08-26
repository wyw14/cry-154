package quality

import (
	"compress/gzip"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"

	"github.com/wyw14/cry-154/internal/model"
)

type CommitWriter interface {
	io.Writer
	Commit() error
	Abort() error
}

type Exporter struct {
	state *State
}

func NewExporter(state *State) *Exporter {
	return &Exporter{state: state}
}

func (exporter *Exporter) Write(runID model.ID, target CommitWriter) error {
	compressor := gzip.NewWriter(target)
	encoder := json.NewEncoder(compressor)
	for _, segment := range exporter.state.ByRun(runID) {
		if err := encoder.Encode(segment); err != nil {
			compressor.Close()
			target.Abort()
			return err
		}
	}
	// Close flushes the remaining compressed data and writes the gzip trailer
	// (CRC32 + uncompressed size). On a full disk this is the last write that
	// can fail, leaving a truncated gzip stream that decompresses to an
	// unexpected EOF. The error must be surfaced and the target aborted rather
	// than committed, otherwise a partial file is published as complete.
	if err := compressor.Close(); err != nil {
		target.Abort()
		return err
	}
	if err := target.Commit(); err != nil {
		target.Abort()
		return err
	}
	return nil
}

type FileCommitWriter struct {
	path      string
	temporary string
	file      *os.File
}

func OpenFileCommitWriter(path string) (*FileCommitWriter, error) {
	if path == "" {
		return nil, errors.New("export path is empty")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	temporary := path + ".tmp"
	file, err := os.Create(temporary)
	if err != nil {
		return nil, err
	}
	return &FileCommitWriter{path: path, temporary: temporary, file: file}, nil
}

func (writer *FileCommitWriter) Write(payload []byte) (int, error) {
	return writer.file.Write(payload)
}

func (writer *FileCommitWriter) Commit() error {
	if err := writer.file.Sync(); err != nil {
		writer.file.Close()
		return err
	}
	if err := writer.file.Close(); err != nil {
		return err
	}
	return os.Rename(writer.temporary, writer.path)
}

func (writer *FileCommitWriter) Abort() error {
	writer.file.Close()
	return os.Remove(writer.temporary)
}
