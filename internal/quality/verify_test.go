package quality_test

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/wyw14/cry-154/internal/quality"
	"github.com/wyw14/cry-154/internal/service"
)

type closeFailWriter struct {
	buffer    bytes.Buffer
	remaining int
	committed bool
}

func (writer *closeFailWriter) Write(payload []byte) (int, error) {
	if writer.remaining <= 0 {
		return 0, errors.New("disk full during compressor close")
	}
	if len(payload) > writer.remaining {
		allowed := writer.remaining
		writer.remaining = 0
		writer.buffer.Write(payload[:allowed])
		return allowed, errors.New("disk full during compressor close")
	}
	writer.remaining -= len(payload)
	return writer.buffer.Write(payload)
}

func (writer *closeFailWriter) Commit() error {
	writer.committed = true
	return nil
}

func (writer *closeFailWriter) Abort() error {
	writer.committed = false
	return nil
}

func TestQualityExportReportsCompressorFinalizationFailure(t *testing.T) {
	system, err := service.NewSystem(context.Background(), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	failing := &closeFailWriter{remaining: 10}
	system.APIState.SetExportWriter(func(string) (quality.CommitWriter, error) { return failing, nil })
	server := httptest.NewServer(system.API)
	defer server.Close()
	request, err := http.NewRequest(http.MethodPost, server.URL+"/api/quality/export", nil)
	if err != nil {
		t.Fatal(err)
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if response.StatusCode != http.StatusInsufficientStorage || failing.committed {
		t.Fatalf("damaged archive was published: status=%d committed=%v", response.StatusCode, failing.committed)
	}
}
