package hello_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"type-b-assessment/src/internal/handler/hello"
)

// mockGreetingService is a mock implementation of the GreetingService interface
type mockGreetingService struct {
	generateGreetingFunc func(name string) (string, error)
}

func (m *mockGreetingService) GenerateGreeting(name string) (string, error) {
	if m.generateGreetingFunc != nil {
		return m.generateGreetingFunc(name)
	}
	return "", nil
}

func TestHandleHelloWorld_Success(t *testing.T) {
	tests := []struct {
		name           string
		queryParam     string
		expectedStatus int
		expectedMsg    string
	}{
		{
			name:           "valid name starting with A",
			queryParam:     "Alice",
			expectedStatus: http.StatusOK,
			expectedMsg:    "Hello Alice",
		},
		{
			name:           "valid name starting with M",
			queryParam:     "Mary",
			expectedStatus: http.StatusOK,
			expectedMsg:    "Hello Mary",
		},
		{
			name:           "valid name starting with lowercase a",
			queryParam:     "alice",
			expectedStatus: http.StatusOK,
			expectedMsg:    "Hello alice",
		},
		{
			name:           "valid name starting with B",
			queryParam:     "Bob",
			expectedStatus: http.StatusOK,
			expectedMsg:    "Hello Bob",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := &mockGreetingService{
				generateGreetingFunc: func(name string) (string, error) {
					return tt.expectedMsg, nil
				},
			}

			req := httptest.NewRequest(http.MethodGet, "/hello-world?name="+tt.queryParam, nil)
			w := httptest.NewRecorder()

			// Execute
			h := hello.NewHelloHandler(mockService)
			h.HandleHelloWorld(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("expected status %d, got %d", tt.expectedStatus, w.Code)
			}

			var response hello.SuccessResponse
			if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
				t.Fatalf("failed to decode response: %v", err)
			}

			if response.Message != tt.expectedMsg {
				t.Errorf("expected message %q, got %q", tt.expectedMsg, response.Message)
			}

			if contentType := w.Header().Get("Content-Type"); contentType != "application/json" {
				t.Errorf("expected Content-Type application/json, got %s", contentType)
			}
		})
	}
}

func TestHandleHelloWorld_Error(t *testing.T) {
	tests := []struct {
		name           string
		queryParam     string
		serviceError   error
		expectedStatus int
		expectedError  string
	}{
		{
			name:           "invalid name starting with N",
			queryParam:     "Nancy",
			serviceError:   errors.New("Invalid Input"),
			expectedStatus: http.StatusBadRequest,
			expectedError:  "Invalid Input",
		},
		{
			name:           "invalid name starting with Z",
			queryParam:     "Zane",
			serviceError:   errors.New("Invalid Input"),
			expectedStatus: http.StatusBadRequest,
			expectedError:  "Invalid Input",
		},
		{
			name:           "empty name",
			queryParam:     "",
			serviceError:   errors.New("Invalid Input"),
			expectedStatus: http.StatusBadRequest,
			expectedError:  "Invalid Input",
		},
		{
			name:           "invalid name starting with lowercase n",
			queryParam:     "nick",
			serviceError:   errors.New("Invalid Input"),
			expectedStatus: http.StatusBadRequest,
			expectedError:  "Invalid Input",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := &mockGreetingService{
				generateGreetingFunc: func(name string) (string, error) {
					return "", tt.serviceError
				},
			}

			req := httptest.NewRequest(http.MethodGet, "/hello-world?name="+tt.queryParam, nil)
			w := httptest.NewRecorder()

			// Execute
			h := hello.NewHelloHandler(mockService)
			h.HandleHelloWorld(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("expected status %d, got %d", tt.expectedStatus, w.Code)
			}

			var response hello.ErrorResponse
			if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
				t.Fatalf("failed to decode response: %v", err)
			}

			if response.Error != tt.expectedError {
				t.Errorf("expected error %q, got %q", tt.expectedError, response.Error)
			}

			if contentType := w.Header().Get("Content-Type"); contentType != "application/json" {
				t.Errorf("expected Content-Type application/json, got %s", contentType)
			}
		})
	}
}

func TestHandleHelloWorld_MethodNotAllowed(t *testing.T) {
	methods := []string{http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodPatch}
	for _, method := range methods {
		t.Run("method_"+method, func(t *testing.T) {
			mockService := &mockGreetingService{}
			h := hello.NewHelloHandler(mockService)

			req := httptest.NewRequest(method, "/hello-world?name=Alice", nil)
			w := httptest.NewRecorder()

			h.HandleHelloWorld(w, req)

			if w.Code != http.StatusMethodNotAllowed {
				t.Errorf("expected status %d, got %d", http.StatusMethodNotAllowed, w.Code)
			}
		})
	}
}

func TestHandleHelloWorld_MissingNameParameter(t *testing.T) {
	mockService := &mockGreetingService{
		generateGreetingFunc: func(name string) (string, error) {
			return "", errors.New("Invalid Input")
		},
	}

	req := httptest.NewRequest(http.MethodGet, "/hello-world", nil)
	w := httptest.NewRecorder()

	h := hello.NewHelloHandler(mockService)
	h.HandleHelloWorld(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, w.Code)
	}

	var response hello.ErrorResponse
	if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if response.Error != "Invalid Input" {
		t.Errorf("expected error %q, got %q", "Invalid Input", response.Error)
	}
}
