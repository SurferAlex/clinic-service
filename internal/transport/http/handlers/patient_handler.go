package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"

	taskdomain "example.com/taskservice/internal/domain/task"
	patientusecase "example.com/taskservice/internal/usecase/patient"
)

type PatientHandler struct {
	usecase patientusecase.Usecase
}

func NewPatientHandler(usecase patientusecase.Usecase) *PatientHandler {
	return &PatientHandler{usecase: usecase}
}

type patientCreateDTO struct {
	FullName string `json:"full_name"`
}

func (h *PatientHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req patientCreateDTO
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	created, err := h.usecase.Create(r.Context(), patientusecase.CreateInput{FullName: req.FullName})
	if err != nil {
		writePatientUsecaseError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, created)
}

func (h *PatientHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := getPatientIDFromPath(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	found, err := h.usecase.GetByID(r.Context(), id)
	if err != nil {
		writePatientUsecaseError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, found)
}

func getPatientIDFromPath(r *http.Request) (int64, error) {
	raw := mux.Vars(r)["id"]
	if raw == "" {
		return 0, errors.New("missing patient id")
	}
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		return 0, errors.New("invalid patient id")
	}
	return id, nil
}

func writePatientUsecaseError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, taskdomain.ErrNotFound):
		writeError(w, http.StatusNotFound, err)
	case errors.Is(err, patientusecase.ErrInvalidInput):
		writeError(w, http.StatusBadRequest, err)
	default:
		writeError(w, http.StatusInternalServerError, err)
	}
}

