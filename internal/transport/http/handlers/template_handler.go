package handlers

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/mux"

	taskdomain "example.com/taskservice/internal/domain/task"
	patientusecase "example.com/taskservice/internal/usecase/patient"
	schedulersvc "example.com/taskservice/internal/usecase/scheduler"
	templateusecase "example.com/taskservice/internal/usecase/template"
)

type TemplateHandler struct {
	templates templateusecase.Usecase
	scheduler *schedulersvc.Service
	patients  patientusecase.Usecase
}

func NewTemplateHandler(templates templateusecase.Usecase, scheduler *schedulersvc.Service, patients patientusecase.Usecase) *TemplateHandler {
	return &TemplateHandler{templates: templates, scheduler: scheduler, patients: patients}
}

func (h *TemplateHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req templateMutationDTO
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	created, err := h.templates.Create(r.Context(), templateusecase.CreateInput{
		PatientID:      req.PatientID,
		Title:          req.Title,
		Description:    req.Description,
		RecurrenceType: req.RecurrenceType,
		Config:         req.Config,
		Active:         req.Active,
	})
	if err != nil {
		writeTemplateUsecaseError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, newTemplateDTO(created))
}

func (h *TemplateHandler) List(w http.ResponseWriter, r *http.Request) {
	templates, err := h.templates.List(r.Context())
	if err != nil {
		writeTemplateUsecaseError(w, err)
		return
	}

	out := make([]templateDTO, 0, len(templates))
	for i := range templates {
		out = append(out, newTemplateDTO(&templates[i]))
	}
	writeJSON(w, http.StatusOK, out)
}

func (h *TemplateHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := getTemplateIDFromRequest(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	tpl, err := h.templates.GetByID(r.Context(), id)
	if err != nil {
		writeTemplateUsecaseError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, newTemplateDTO(tpl))
}

func (h *TemplateHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := getTemplateIDFromRequest(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	var req templateMutationDTO
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	updated, err := h.templates.Update(r.Context(), id, templateusecase.UpdateInput{
		PatientID:      req.PatientID,
		Title:          req.Title,
		Description:    req.Description,
		RecurrenceType: req.RecurrenceType,
		Config:         req.Config,
		Active:         req.Active,
	})
	if err != nil {
		writeTemplateUsecaseError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, newTemplateDTO(updated))
}

func (h *TemplateHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := getTemplateIDFromRequest(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	if err := h.templates.Delete(r.Context(), id); err != nil {
		writeTemplateUsecaseError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *TemplateHandler) Generate(w http.ResponseWriter, r *http.Request) {
	if h.scheduler == nil {
		writeError(w, http.StatusNotImplemented, errors.New("scheduler is not configured"))
		return
	}

	from, to, err := parseFromTo(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	result, err := h.scheduler.Generate(r.Context(), from, to)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}

	writeJSON(w, http.StatusOK, result)
}

func (h *TemplateHandler) CreateForPatient(w http.ResponseWriter, r *http.Request) {
	patientID, err := getPatientIDFromRequest(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	if h.patients == nil {
		writeError(w, http.StatusNotImplemented, errors.New("patients are not configured"))
		return
	}
	if _, err := h.patients.GetByID(r.Context(), patientID); err != nil {
		writePatientLookupError(w, err)
		return
	}

	var req templateMutationDTO
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	created, err := h.templates.Create(r.Context(), templateusecase.CreateInput{
		PatientID:      patientID,
		Title:          req.Title,
		Description:    req.Description,
		RecurrenceType: req.RecurrenceType,
		Config:         req.Config,
		Active:         req.Active,
	})
	if err != nil {
		writeTemplateUsecaseError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, newTemplateDTO(created))
}

func (h *TemplateHandler) GenerateForPatient(w http.ResponseWriter, r *http.Request) {
	if h.scheduler == nil {
		writeError(w, http.StatusNotImplemented, errors.New("scheduler is not configured"))
		return
	}

	patientID, err := getPatientIDFromRequest(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	if h.patients == nil {
		writeError(w, http.StatusNotImplemented, errors.New("patients are not configured"))
		return
	}
	if _, err := h.patients.GetByID(r.Context(), patientID); err != nil {
		writePatientLookupError(w, err)
		return
	}

	from, to, err := parseFromTo(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	result, err := h.scheduler.GenerateByPatient(r.Context(), patientID, from, to)
	if err != nil {
		writeTemplateUsecaseError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, result)
}

func parseFromTo(r *http.Request) (time.Time, time.Time, error) {
	q := r.URL.Query()
	fromRaw := q.Get("from")
	toRaw := q.Get("to")
	if fromRaw == "" || toRaw == "" {
		return time.Time{}, time.Time{}, errors.New("from and to are required (YYYY-MM-DD)")
	}

	from, err := time.ParseInLocation("2006-01-02", fromRaw, time.UTC)
	if err != nil {
		return time.Time{}, time.Time{}, errors.New("invalid from date")
	}
	to, err := time.ParseInLocation("2006-01-02", toRaw, time.UTC)
	if err != nil {
		return time.Time{}, time.Time{}, errors.New("invalid to date")
	}

	return from, to, nil
}

func getTemplateIDFromRequest(r *http.Request) (int64, error) {
	raw := mux.Vars(r)["id"]
	if raw == "" {
		return 0, errors.New("missing template id")
	}
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		return 0, errors.New("invalid template id")
	}
	return id, nil
}

func getPatientIDFromRequest(r *http.Request) (int64, error) {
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

func writeTemplateUsecaseError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, taskdomain.ErrNotFound):
		writeError(w, http.StatusNotFound, err)
	case errors.Is(err, templateusecase.ErrInvalidInput):
		writeError(w, http.StatusBadRequest, err)
	default:
		writeError(w, http.StatusInternalServerError, err)
	}
}

func writePatientLookupError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, taskdomain.ErrNotFound):
		writeError(w, http.StatusNotFound, err)
	case errors.Is(err, patientusecase.ErrInvalidInput):
		writeError(w, http.StatusBadRequest, err)
	default:
		writeError(w, http.StatusInternalServerError, err)
	}
}
