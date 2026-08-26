package api

import (
	"net/http"
	"strconv"
	"time"

	"github.com/wyw14/cry-154/internal/model"
	"github.com/wyw14/cry-154/internal/quality"
)

type QualityHandler struct {
	integration *Integration
	exporter    *quality.Exporter
	state       *State
}

func NewQualityHandler(integration *Integration, exporter *quality.Exporter, state *State) *QualityHandler {
	return &QualityHandler{integration: integration, exporter: exporter, state: state}
}

func (handler *QualityHandler) Query(writer http.ResponseWriter, request *http.Request) {
	delay := time.Duration(0)
	if raw := request.URL.Query().Get("delay_ms"); raw != "" {
		if value, err := strconv.Atoi(raw); err == nil {
			delay = time.Duration(value) * time.Millisecond
		}
	}
	runID := model.ID(request.URL.Query().Get("run_id"))
	segments, err := handler.integration.QueryQuality(request.Context(), runID, delay)
	if err != nil {
		writeJSON(writer, http.StatusGatewayTimeout, FailurePayload("quality query", err))
		return
	}
	writeJSON(writer, http.StatusOK, segments)
}

func (handler *QualityHandler) Export(writer http.ResponseWriter, request *http.Request) {
	target, err := handler.state.ExportWriter()
	if err != nil {
		writeJSON(writer, http.StatusInternalServerError, FailurePayload("quality export", err))
		return
	}
	runID := model.ID(request.URL.Query().Get("run_id"))
	if err := handler.exporter.Write(runID, target); err != nil {
		writeJSON(writer, http.StatusInsufficientStorage, FailurePayload("quality export", err))
		return
	}
	writeJSON(writer, http.StatusOK, map[string]string{"path": handler.state.ExportPath(), "status": "complete"})
}

func (handler *QualityHandler) Vision(writer http.ResponseWriter, request *http.Request) {
	active, received, updated := handler.integration.VisionStatus()
	writeJSON(writer, http.StatusOK, map[string]interface{}{"active": active, "received": received, "updated_at": updated})
}
