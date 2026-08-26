package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/wyw14/cry-154/internal/model"
	"github.com/wyw14/cry-154/internal/quality"
	"github.com/wyw14/cry-154/internal/run"
)

type Server struct {
	router      chi.Router
	state       *State
	runs        *RunHandler
	quality     *QualityHandler
	integration *Integration
	stream      *StreamCoordinator
	operations  Operations
}

type Operations interface {
	Start(context.Context, string) (model.RunSnapshot, error)
	ProcessRecipe(context.Context, model.Recipe) error
	Finish(context.Context) error
	CaptureFrame(context.Context, model.VisionFrame) (model.QualitySegment, error)
	SetUtility(bool, float64, float64) interface{}
	RecoveryIncidents() []model.Incident
	ResolveRecovery(model.ID) bool
}

func NewServer(state *State, runs *run.Integration, qualityCoordinator *quality.Coordinator, exporter *quality.Exporter, integration *Integration, operations Operations) *Server {
	server := &Server{
		state:       state,
		runs:        NewRunHandler(runs),
		quality:     NewQualityHandler(integration, exporter, state),
		integration: integration,
		stream:      NewStreamCoordinator(),
		operations:  operations,
	}
	router := chi.NewRouter()
	router.Get("/healthz", server.health)
	router.Get("/api/operations", server.runs.Operations)
	router.Post("/api/operations", server.runs.Start)
	router.Post("/api/operations/advance", server.runs.Advance)
	router.Post("/api/operations/cutover", server.runs.Cutover)
	router.Get("/api/equipment", server.equipment)
	router.Get("/api/interlocks", server.interlocks)
	router.Get("/api/incidents", server.incidents)
	router.Post("/api/process/start", server.startProcess)
	router.Post("/api/process/recipe", server.processRecipe)
	router.Post("/api/process/finish", server.finishProcess)
	router.Post("/api/vision/frames", server.captureFrame)
	router.Post("/api/utility/conditions", server.utilityConditions)
	router.Post("/api/incidents/{id}/resolve", server.resolveIncident)
	router.Get("/api/quality/history", server.quality.Query)
	router.Post("/api/quality/export", server.quality.Export)
	router.Get("/api/vision/status", server.quality.Vision)
	router.Get("/api/stenter/recipe", server.stenterRecipe)
	router.Get("/api/stenter/preview", server.stenterPreview)
	router.Get("/api/stream", server.statusStream)
	server.router = router
	return server
}

func (server *Server) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	server.router.ServeHTTP(writer, request)
}

func (server *Server) Router() http.Handler {
	return server.router
}

func (server *Server) health(writer http.ResponseWriter, request *http.Request) {
	writeJSON(writer, http.StatusOK, map[string]interface{}{"status": "ok", "time": time.Now().UTC(), "operation": model.NewID()})
}

func (server *Server) equipment(writer http.ResponseWriter, request *http.Request) {
	writeJSON(writer, http.StatusOK, server.state.Equipment())
}

func (server *Server) incidents(writer http.ResponseWriter, request *http.Request) {
	writeJSON(writer, http.StatusOK, server.operations.RecoveryIncidents())
}

func (server *Server) interlocks(writer http.ResponseWriter, request *http.Request) {
	snapshot, actions, err := server.integration.Interlocks(request.Context(), model.ID(request.URL.Query().Get("run_id")))
	status := http.StatusOK
	if err != nil {
		status = http.StatusServiceUnavailable
	}
	writeJSON(writer, status, map[string]interface{}{"utility": snapshot, "actions": actions, "error": errorString(err)})
}

func (server *Server) stenterRecipe(writer http.ResponseWriter, request *http.Request) {
	writeJSON(writer, http.StatusOK, server.integration.ApprovedStenter())
}

func (server *Server) stenterPreview(writer http.ResponseWriter, request *http.Request) {
	disabled, _ := strconv.Atoi(request.URL.Query().Get("disabled"))
	preview, err := server.integration.PreviewStenter(disabled)
	if err != nil {
		writeJSON(writer, http.StatusNotFound, FailurePayload("stenter preview", err))
		return
	}
	writeJSON(writer, http.StatusOK, preview)
}

func (server *Server) statusStream(writer http.ResponseWriter, request *http.Request) {
	writer.Header().Set("Content-Type", "application/x-ndjson")
	writer.WriteHeader(http.StatusOK)
	if flusher, ok := writer.(http.Flusher); ok {
		flusher.Flush()
	}
	tension, qualityUpdates, cancel := server.integration.Updates(request.Context())
	defer cancel()
	fragmented := FragmentWriter{Writer: writer, Delay: time.Microsecond}
	if err := server.stream.Stream(request.Context(), fragmented, tension, qualityUpdates); err != nil {
		return
	}
}

func (server *Server) startProcess(writer http.ResponseWriter, request *http.Request) {
	var input struct {
		RollID string `json:"roll_id"`
	}
	if err := json.NewDecoder(request.Body).Decode(&input); err != nil {
		writeJSON(writer, http.StatusBadRequest, FailurePayload("process start", err))
		return
	}
	snapshot, err := server.operations.Start(request.Context(), input.RollID)
	if err != nil {
		writeJSON(writer, http.StatusConflict, FailurePayload("process start", err))
		return
	}
	writeJSON(writer, http.StatusCreated, snapshot)
}

func (server *Server) processRecipe(writer http.ResponseWriter, request *http.Request) {
	var recipe model.Recipe
	if err := json.NewDecoder(request.Body).Decode(&recipe); err != nil {
		writeJSON(writer, http.StatusBadRequest, FailurePayload("process recipe", err))
		return
	}
	if err := server.operations.ProcessRecipe(request.Context(), recipe); err != nil {
		writeJSON(writer, http.StatusConflict, FailurePayload("process recipe", err))
		return
	}
	writeJSON(writer, http.StatusOK, map[string]string{"status": "dyeing"})
}

func (server *Server) finishProcess(writer http.ResponseWriter, request *http.Request) {
	if err := server.operations.Finish(request.Context()); err != nil {
		writeJSON(writer, http.StatusConflict, FailurePayload("process finish", err))
		return
	}
	writeJSON(writer, http.StatusOK, map[string]string{"status": "stentering"})
}

func (server *Server) captureFrame(writer http.ResponseWriter, request *http.Request) {
	var frame model.VisionFrame
	if err := json.NewDecoder(request.Body).Decode(&frame); err != nil {
		writeJSON(writer, http.StatusBadRequest, FailurePayload("capture frame", err))
		return
	}
	segment, err := server.operations.CaptureFrame(request.Context(), frame)
	if err != nil {
		writeJSON(writer, http.StatusConflict, FailurePayload("capture frame", err))
		return
	}
	writeJSON(writer, http.StatusCreated, segment)
}

func (server *Server) utilityConditions(writer http.ResponseWriter, request *http.Request) {
	var input struct {
		Steam bool    `json:"steam"`
		Water float64 `json:"water"`
		Air   float64 `json:"air"`
	}
	if err := json.NewDecoder(request.Body).Decode(&input); err != nil {
		writeJSON(writer, http.StatusBadRequest, FailurePayload("utility conditions", err))
		return
	}
	writeJSON(writer, http.StatusOK, server.operations.SetUtility(input.Steam, input.Water, input.Air))
}

func (server *Server) resolveIncident(writer http.ResponseWriter, request *http.Request) {
	id := model.ID(chi.URLParam(request, "id"))
	if !server.operations.ResolveRecovery(id) {
		writeJSON(writer, http.StatusNotFound, FailurePayload("resolve incident", errors.New("incident not found")))
		return
	}
	writeJSON(writer, http.StatusOK, map[string]string{"status": "resolved"})
}

func writeJSON(writer http.ResponseWriter, status int, value interface{}) {
	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(status)
	json.NewEncoder(writer).Encode(value)
}

func errorString(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}
