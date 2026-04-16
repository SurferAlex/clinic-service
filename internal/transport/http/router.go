package transporthttp

import (
	"net/http"

	"github.com/gorilla/mux"

	swaggerdocs "example.com/taskservice/internal/transport/http/docs"
	httphandlers "example.com/taskservice/internal/transport/http/handlers"
)

func NewRouter(patientHandler *httphandlers.PatientHandler, taskHandler *httphandlers.TaskHandler, templateHandler *httphandlers.TemplateHandler, docsHandler *swaggerdocs.Handler) *mux.Router {
	router := mux.NewRouter().StrictSlash(true)

	router.HandleFunc("/swagger/openapi.json", docsHandler.ServeSpec).Methods(http.MethodGet)
	router.HandleFunc("/swagger/", docsHandler.ServeUI).Methods(http.MethodGet)
	router.HandleFunc("/swagger", docsHandler.RedirectToUI).Methods(http.MethodGet)

	api := router.PathPrefix("/api/v1").Subrouter()

	api.HandleFunc("/patients", patientHandler.Create).Methods(http.MethodPost)
	api.HandleFunc("/patients/{id:[0-9]+}", patientHandler.GetByID).Methods(http.MethodGet)
	api.HandleFunc("/patients/{id:[0-9]+}/templates", templateHandler.CreateForPatient).Methods(http.MethodPost)
	api.HandleFunc("/patients/{id:[0-9]+}/templates/generate", templateHandler.GenerateForPatient).Methods(http.MethodPost)

	api.HandleFunc("/tasks", taskHandler.Create).Methods(http.MethodPost)
	api.HandleFunc("/tasks", taskHandler.List).Methods(http.MethodGet)
	api.HandleFunc("/tasks/{id:[0-9]+}", taskHandler.GetByID).Methods(http.MethodGet)
	api.HandleFunc("/tasks/{id:[0-9]+}", taskHandler.Update).Methods(http.MethodPut)
	api.HandleFunc("/tasks/{id:[0-9]+}", taskHandler.Delete).Methods(http.MethodDelete)

	api.HandleFunc("/templates", templateHandler.Create).Methods(http.MethodPost)
	api.HandleFunc("/templates", templateHandler.List).Methods(http.MethodGet)
	api.HandleFunc("/templates/generate", templateHandler.Generate).Methods(http.MethodPost)
	api.HandleFunc("/templates/{id:[0-9]+}", templateHandler.GetByID).Methods(http.MethodGet)
	api.HandleFunc("/templates/{id:[0-9]+}", templateHandler.Update).Methods(http.MethodPut)
	api.HandleFunc("/templates/{id:[0-9]+}", templateHandler.Delete).Methods(http.MethodDelete)

	return router
}
