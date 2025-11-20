package hello

import (
	"encoding/json"
	"log"
	"net/http"

	"type-b-assessment/src/internal/service"
)

type HelloHandler struct {
	greetingService service.GreetingService
}

func NewHelloHandler(greetingService service.GreetingService) *HelloHandler {
	return &HelloHandler{
		greetingService: greetingService,
	}
}

func (h *HelloHandler) HandleHelloWorld(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		h.respondWithError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	name := r.URL.Query().Get("name")
	message, err := h.greetingService.GenerateGreeting(name)
	if err != nil {
		h.respondWithError(w, http.StatusBadRequest, err.Error())
		return
	}

	h.respondWithSuccess(w, message)
}

func (h *HelloHandler) respondWithSuccess(w http.ResponseWriter, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	response := SuccessResponse{Message: message}
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("Error encoding success response: %v", err)
	}
}

func (h *HelloHandler) respondWithError(w http.ResponseWriter, statusCode int, errorMessage string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	response := ErrorResponse{Error: errorMessage}
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("Error encoding error response: %v", err)
	}
}
