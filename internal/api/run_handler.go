package api

import (
	"encoding/json"
	"net/http"

	"github.com/wyw14/cry-154/internal/model"
	"github.com/wyw14/cry-154/internal/run"
)

type RunHandler struct {
	runs *run.Integration
}

func NewRunHandler(runs *run.Integration) *RunHandler {
	return &RunHandler{runs: runs}
}

func (handler *RunHandler) Operations(writer http.ResponseWriter, request *http.Request) {
	writeJSON(writer, http.StatusOK, handler.runs.Snapshot())
}

func (handler *RunHandler) Start(writer http.ResponseWriter, request *http.Request) {
	var input struct {
		RollID   string `json:"roll_id"`
		RecipeID string `json:"recipe_id"`
	}
	if err := json.NewDecoder(request.Body).Decode(&input); err != nil {
		writeJSON(writer, http.StatusBadRequest, FailurePayload("start", err))
		return
	}
	snapshot, err := handler.runs.StartRun(request.Context(), input.RollID, input.RecipeID)
	if err != nil {
		writeJSON(writer, http.StatusConflict, FailurePayload("start", err))
		return
	}
	writeJSON(writer, http.StatusCreated, snapshot)
}

func (handler *RunHandler) Advance(writer http.ResponseWriter, request *http.Request) {
	var input struct {
		Stage model.Stage `json:"stage"`
	}
	if err := json.NewDecoder(request.Body).Decode(&input); err != nil {
		writeJSON(writer, http.StatusBadRequest, FailurePayload("advance", err))
		return
	}
	snapshot, err := handler.runs.Advance(request.Context(), input.Stage)
	if err != nil {
		writeJSON(writer, http.StatusConflict, FailurePayload("advance", err))
		return
	}
	writeJSON(writer, http.StatusOK, snapshot)
}

func (handler *RunHandler) Cutover(writer http.ResponseWriter, request *http.Request) {
	var input struct {
		RollID string `json:"roll_id"`
	}
	if err := json.NewDecoder(request.Body).Decode(&input); err != nil {
		writeJSON(writer, http.StatusBadRequest, FailurePayload("cutover", err))
		return
	}
	snapshot, err := handler.runs.CommitCutover(request.Context(), input.RollID)
	if err != nil {
		writeJSON(writer, http.StatusConflict, FailurePayload("cutover", err))
		return
	}
	writeJSON(writer, http.StatusOK, snapshot)
}
