package auths_test

import (
	"booking_service/src/internal/models"
	"booking_service/src/internal/models/response"
	"booking_service/src/internal/models/response/errors"
	"booking_service/src/internal/server/auths"
	"booking_service/src/internal/app/auth"

	jwtgen "booking_service/src/pkg/jwt"
	"booking_service/src/test"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func NewAuthApiServiceMock() *auths.AuthApiService {
	mockRepo := test.NewMockPostgres()
	lg := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))
	app := auth.NewAuthAPP(lg, mockRepo, &jwtgen.JwtAPI{}) 
	authService := auths.NewAuthApiService(lg, app)
	return authService
}


var (
	authService = NewAuthApiServiceMock()
)

func TestAuthApiService_DummyLoginHandler(t *testing.T) {

	testCases := []struct {
		name           string
		rawBody        string
		expectedStatus int
		expectedToken  bool
		errorContains  string
	}{
		{
			name:           "Valid admin role",
			rawBody:        `{"role": "admin"}`,
			expectedStatus: http.StatusOK,
			expectedToken:  true,
		},
		{
			name:           "Valid user role",
			rawBody:        `{"role": "user"}`,
			expectedStatus: http.StatusOK,
			expectedToken:  true,
		},
		{
			name:           "Invalid role",
			rawBody:        `{"role": "invalid"}`,
			expectedStatus: http.StatusBadRequest,
			errorContains:  "Invalid role",
		},
		{
			name:           "Empty role",
			rawBody:        `{"role": ""}`,
			expectedStatus: http.StatusBadRequest,
			errorContains:  "Invalid role",
		},
		{
			name:           "Missing role field",
			rawBody:        `{}`,
			expectedStatus: http.StatusBadRequest,
			errorContains:  "Invalid role",
		},
		{
			name:           "Malformed JSON",
			rawBody:        `invalid json`,
			expectedStatus: http.StatusBadRequest,
			errorContains:  "Invalid request body",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {

			req, err := http.NewRequest("POST", "/dummyLogin", strings.NewReader(tc.rawBody))
			if err != nil {
				t.Fatal(err)
			}
			req.Header.Set("Content-Type", "application/json")

			w := httptest.NewRecorder()

			authService.DummyLoginHandler(w, req)

			if w.Code != tc.expectedStatus {
				t.Errorf("Expected status %d, got %d", tc.expectedStatus, w.Code)
			}

			var response models.Token
			var errorResponse errors.ErrorResponse

			if err := json.Unmarshal(w.Body.Bytes(), &response); err == nil && tc.expectedToken {

				if response.Token == "" {
					t.Error("Expected non-empty token in response")
				}

			} else if tc.errorContains != "" {
			
				if err := json.Unmarshal(w.Body.Bytes(), &errorResponse); err != nil {
					t.Fatal("Failed to unmarshal error response")
				}

				if errorResponse.Error_ == nil || !strings.Contains(errorResponse.Error_.Message, tc.errorContains) {
					t.Errorf("Expected error message to contain '%s', got '%s'", tc.errorContains, errorResponse.Error_.Message)
				}
			}
		})
	}
}

func TestAuthApiService_RegisterHandler(t *testing.T) {
	
	testCases := []struct {
		name           string
		rawBody        string
		expectedStatus int
		expectedUser   bool
		errorContains  string
	}{
		{
			name: "Successful registration",
			rawBody: `{"email":"user@example.com","password":"StrongPass123!","role":"user"}`,
			expectedStatus: http.StatusCreated,
			expectedUser: true,
		},
		{
			name: "Missing email",
			rawBody:  `{"password":"StrongPass123!","role":"user"}`,
			expectedStatus: http.StatusBadRequest,
			errorContains: "Invalid request body",
			expectedUser: false,
		},
		{
			name: "Missing password",
			rawBody:  `{"email":"user@example.com","role":"user"}`,
			expectedStatus: http.StatusBadRequest,
			errorContains: "Invalid request body",
			expectedUser: false,
		},
		{
			name:            "Missing role",
			rawBody:         `{"email":"user@example.com","password":"StrongPass123!"}`,
			expectedStatus:  http.StatusBadRequest,
			errorContains:   "Invalid role",
			expectedUser: false,
		},
		{
			name:            "Invalid role value",
			rawBody:         `{"email":"user@example.com","password":"StrongPass123!","role":"adminx"}`,
			expectedStatus:  http.StatusBadRequest,
			errorContains:   "Invalid role",
			expectedUser: false,
		},
		{
			name: "Email already exists",
			rawBody: `{"email":"user@example.com","password":"StrongPass123!","role":"user"}`,
			expectedStatus: http.StatusBadRequest,
			errorContains: "Email already taken",
			expectedUser: false,
		},		
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {

			req, err := http.NewRequest("POST", "/register", strings.NewReader(tc.rawBody))
			if err != nil {
				t.Fatal(err)
			}
			req.Header.Set("Content-Type", "application/json")

			w := httptest.NewRecorder()

			authService.RegisterHandler(w, req)

			if w.Code != tc.expectedStatus {
				t.Errorf("Expected status %d, got %d", tc.expectedStatus, w.Code)
			}


			var response response.InlineResponse201
			var errorResponse errors.ErrorResponse

			if err := json.Unmarshal(w.Body.Bytes(), &response); err == nil && tc.expectedUser {

				if response.User.Id == "" {
					t.Error("Expected non-empty user in response")
				}

			} else if tc.errorContains != "" {
				
				if err := json.Unmarshal(w.Body.Bytes(), &errorResponse); err != nil {
					t.Fatal("Failed to unmarshal error response")
				}

				if errorResponse.Error_ == nil || !strings.Contains(errorResponse.Error_.Message, tc.errorContains) {
					t.Errorf("Expected error message to contain '%s', got '%s'", tc.errorContains, errorResponse.Error_.Message)
				}
			}
		})
	}
}

func TestAuthApiService_LoginHandler(t *testing.T) {

	testCases := []struct {
		name           string
		rawBody        string
		expectedStatus int
		expectedToken  bool
		errorContains  string
	}{
		{
			name: "Successful login",
			rawBody: `{"email":"user@example.com","password":"StrongPass123!","role":"user"}`,
			expectedStatus: http.StatusOK,
			expectedToken: true,
		},
		{
			name: "Bad email",
			rawBody: `{"email":"users@example.com","password":"StrongPass123!","role":"user"}`,
			expectedStatus: http.StatusUnauthorized,
			errorContains: "Invalid credentials",
		},
		{
			name: "Bad password",
			rawBody: `{"email":"users@example.com","password":"StrongPass123","role":"user"}`,
			expectedStatus: http.StatusUnauthorized,
			errorContains: "Invalid credentials",
		},
		{
			name:             "Missing email",
			rawBody:          `{"password":"StrongPass123!"}`,
			expectedStatus:   http.StatusUnauthorized,
			errorContains:    "Invalid credentials",
		},
		{
			name:             "Missing password",
			rawBody:          `{"email":"user@example.com"}`,
			expectedStatus:   http.StatusUnauthorized,
			errorContains:    "Invalid credentials",
		},
		{
			name:             "Bad body",
			rawBody:          `{"email":"user@example.com"`,
			expectedStatus:   http.StatusBadRequest,
			errorContains:    "Invalid request body",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {

			req, err := http.NewRequest("POST", "/login", strings.NewReader(tc.rawBody))
			if err != nil {
				t.Fatal(err)
			}
			req.Header.Set("Content-Type", "application/json")

			w := httptest.NewRecorder()

			authService.LoginHandler(w, req)

			if w.Code != tc.expectedStatus {
				t.Errorf("Expected status %d, got %d", tc.expectedStatus, w.Code)
			}


			var response models.Token
			var errorResponse errors.ErrorResponse

			if err := json.Unmarshal(w.Body.Bytes(), &response); err == nil && tc.expectedToken {

				if response.Token == "" {
					t.Error("Expected non-empty token in response")
				}

			} else if tc.errorContains != "" {
				
				if err := json.Unmarshal(w.Body.Bytes(), &errorResponse); err != nil {
					t.Fatal("Failed to unmarshal error response")
				}

				if errorResponse.Error_ == nil || !strings.Contains(errorResponse.Error_.Message, tc.errorContains) {
					t.Errorf("Expected error message to contain '%s', got '%s'", tc.errorContains, errorResponse.Error_.Message)
				}
			}
		})
	}
}