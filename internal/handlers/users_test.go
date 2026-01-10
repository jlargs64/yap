package handlers

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jlargs64/yap/internal/database"
)

const testUserUUID = "550e8400-e29b-41d4-a716-446655440000"

// mockUserQuerier is a mock implementation of UserQuerier for testing
type mockUserQuerier struct {
	getUserByIdFn       func(ctx context.Context, id uuid.UUID) (database.User, error)
	getUserByEmailFn    func(ctx context.Context, email string) (database.User, error)
	getUserByUsernameFn func(ctx context.Context, username string) (database.User, error)
}

func (m *mockUserQuerier) GetUserById(ctx context.Context, id uuid.UUID) (database.User, error) {
	if m.getUserByIdFn != nil {
		return m.getUserByIdFn(ctx, id)
	}
	return database.User{}, errors.New("GetUserById not implemented")
}

func (m *mockUserQuerier) GetUserByEmail(ctx context.Context, email string) (database.User, error) {
	if m.getUserByEmailFn != nil {
		return m.getUserByEmailFn(ctx, email)
	}
	return database.User{}, errors.New("GetUserByEmail not implemented")
}

func (m *mockUserQuerier) GetUserByUsername(ctx context.Context, username string) (database.User, error) {
	if m.getUserByUsernameFn != nil {
		return m.getUserByUsernameFn(ctx, username)
	}
	return database.User{}, errors.New("GetUserByUsername not implemented")
}

// newTestUserHandler creates a UserHandler with a mock for testing
func newTestUserHandler(mock *mockUserQuerier) *UserHandler {
	return &UserHandler{
		db:        mock,
		jwtSecret: "test-secret",
	}
}

// testUser returns a sample database.User for testing
func testUser() database.User {
	return database.User{
		ID:             uuid.MustParse(testUserUUID),
		Username:       "testuser",
		Email:          "test@example.com",
		HashedPassword: "hashedpassword123",
		FavoriteColor:  "blue",
		Birthday:       time.Date(1990, 1, 1, 0, 0, 0, 0, time.UTC),
		LastLoggedIn:   sql.NullTime{Time: time.Now(), Valid: true},
		IsDeleted:      false,
		CreatedAt:      time.Now(),
		UpdatedAt:      sql.NullTime{},
	}
}

func TestGetUser(t *testing.T) {
	tests := []struct {
		name           string
		queryString    string
		mockDB         *mockUserQuerier
		expectedStatus int
		checkBody      func(t *testing.T, body []byte)
	}{
		{
			name:        "get valid user by id",
			queryString: "?id=550e8400-e29b-41d4-a716-446655440000",
			mockDB: &mockUserQuerier{
				getUserByIdFn: func(ctx context.Context, id uuid.UUID) (database.User, error) {
					if id.String() != testUserUUID {
						t.Errorf("expected id %s, got %s", testUserUUID, id.String())
					}
					return testUser(), nil
				},
			},
			expectedStatus: http.StatusOK,
			checkBody: func(t *testing.T, body []byte) {
				var user User
				if err := json.Unmarshal(body, &user); err != nil {
					t.Fatalf("failed to unmarshal response: %v", err)
				}
				if user.Username != "testuser" {
					t.Errorf("expected username testuser, got %s", user.Username)
				}
				if user.Email != "test@example.com" {
					t.Errorf("expected email test@example.com, got %s", user.Email)
				}
			},
		},
		{
			name:        "get valid user by email",
			queryString: "?email=test@example.com",
			mockDB: &mockUserQuerier{
				getUserByEmailFn: func(ctx context.Context, email string) (database.User, error) {
					if email != "test@example.com" {
						t.Errorf("expected email test@example.com, got %s", email)
					}
					return testUser(), nil
				},
			},
			expectedStatus: http.StatusOK,
			checkBody: func(t *testing.T, body []byte) {
				var user User
				if err := json.Unmarshal(body, &user); err != nil {
					t.Fatalf("failed to unmarshal response: %v", err)
				}
				if user.Email != "test@example.com" {
					t.Errorf("expected email test@example.com, got %s", user.Email)
				}
			},
		},
		{
			name:        "get valid user by username",
			queryString: "?username=testuser",
			mockDB: &mockUserQuerier{
				getUserByUsernameFn: func(ctx context.Context, username string) (database.User, error) {
					if username != "testuser" {
						t.Errorf("expected username testuser, got %s", username)
					}
					return testUser(), nil
				},
			},
			expectedStatus: http.StatusOK,
			checkBody: func(t *testing.T, body []byte) {
				var user User
				if err := json.Unmarshal(body, &user); err != nil {
					t.Fatalf("failed to unmarshal response: %v", err)
				}
				if user.Username != "testuser" {
					t.Errorf("expected username testuser, got %s", user.Username)
				}
			},
		},
		{
			name:           "return bad request when invalid query param is provided",
			queryString:    "?foo=bar",
			mockDB:         &mockUserQuerier{},
			expectedStatus: http.StatusBadRequest,
			checkBody:      nil,
		},
		{
			name:           "return bad request when no query param is provided",
			queryString:    "",
			mockDB:         &mockUserQuerier{},
			expectedStatus: http.StatusBadRequest,
			checkBody:      nil,
		},
		{
			name:        "ignore soft deleted user",
			queryString: "?id=550e8400-e29b-41d4-a716-446655440000",
			mockDB: &mockUserQuerier{
				getUserByIdFn: func(ctx context.Context, id uuid.UUID) (database.User, error) {
					// Simulate DB returning no rows for deleted user
					return database.User{}, sql.ErrNoRows
				},
			},
			expectedStatus: http.StatusInternalServerError,
			checkBody:      nil,
		},
		{
			name:           "invalid uuid returns error",
			queryString:    "?id=not-a-valid-uuid",
			mockDB:         &mockUserQuerier{},
			expectedStatus: http.StatusBadRequest,
			checkBody:      nil,
		},
		{
			name:        "db error returns internal server error",
			queryString: "?email=test@example.com",
			mockDB: &mockUserQuerier{
				getUserByEmailFn: func(ctx context.Context, email string) (database.User, error) {
					return database.User{}, errors.New("database connection failed")
				},
			},
			expectedStatus: http.StatusInternalServerError,
			checkBody:      nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := newTestUserHandler(tt.mockDB)

			req := httptest.NewRequest(http.MethodGet, "/users"+tt.queryString, nil)
			w := httptest.NewRecorder()

			handler.GetUser(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("expected status %d, got %d", tt.expectedStatus, w.Code)
			}

			if tt.checkBody != nil {
				tt.checkBody(t, w.Body.Bytes())
			}
		})
	}
}

func TestDetectUserQueryType(t *testing.T) {
	tests := []struct {
		name          string
		queryString   string
		expectedType  string
		expectedValue string
		expectError   bool
	}{
		{
			name:          "detects id query",
			queryString:   "?id=123",
			expectedType:  "id",
			expectedValue: "123",
			expectError:   false,
		},
		{
			name:          "detects email query",
			queryString:   "?email=test@example.com",
			expectedType:  "email",
			expectedValue: "test@example.com",
			expectError:   false,
		},
		{
			name:          "detects username query",
			queryString:   "?username=testuser",
			expectedType:  "username",
			expectedValue: "testuser",
			expectError:   false,
		},
		{
			name:          "id takes priority over email",
			queryString:   "?id=123&email=test@example.com",
			expectedType:  "id",
			expectedValue: "123",
			expectError:   false,
		},
		{
			name:          "no query returns error",
			queryString:   "",
			expectedType:  "",
			expectedValue: "",
			expectError:   true,
		},
		{
			name:          "unknown query returns error",
			queryString:   "?foo=bar",
			expectedType:  "",
			expectedValue: "",
			expectError:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/users"+tt.queryString, nil)

			queryType, queryValue, err := detectUserQueryType(req)

			if tt.expectError && err == nil {
				t.Error("expected error but got nil")
			}
			if !tt.expectError && err != nil {
				t.Errorf("unexpected error: %v", err)
			}
			if queryType != tt.expectedType {
				t.Errorf("expected type %s, got %s", tt.expectedType, queryType)
			}
			if queryValue != tt.expectedValue {
				t.Errorf("expected value %s, got %s", tt.expectedValue, queryValue)
			}
		})
	}
}
