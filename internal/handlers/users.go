package handlers

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jlargs64/yap/internal/database"
)

type UserQuerier interface {
	GetUserById(ctx context.Context, id uuid.UUID) (database.User, error)
	GetUserByEmail(ctx context.Context, email string) (database.User, error)
	GetUserByUsername(ctx context.Context, username string) (database.User, error)
}

type UserHandler struct {
	db        UserQuerier
	jwtSecret string
}

// NewUserHandler creates a new user handler based on the server config
func NewUserHandler(queries *database.Queries, jwtSecret string) *UserHandler {
	return &UserHandler{
		db:        queries,
		jwtSecret: jwtSecret,
	}
}

type User struct {
	ID            uuid.UUID    `json:"id"`
	Email         string       `json:"email"`
	Username      string       `json:"username"`
	FavoriteColor string       `json:"favorite_color"`
	Birthday      time.Time    `json:"birthday"`
	LastLoggedIn  sql.NullTime `json:"last_logged_in"`
}

// createUserResponse takes a database user and returns a
// filtered version excluding fields such as password
func createUserResponse(user database.User) User {
	return User{
		user.ID,
		user.Email,
		user.Username,
		user.FavoriteColor,
		user.Birthday,
		user.LastLoggedIn,
	}
}

// GetUser will get a user based on a query parameter of id/email/ or username.
func (h *UserHandler) GetUser(w http.ResponseWriter, r *http.Request) {
	queryType, queryValue, err := detectUserQueryType(r)
	if err != nil {
		SendErrorResponse(w, http.StatusBadRequest, "no query type of id, email, or username provided", nil)
		return
	}

	var user database.User
	switch queryType {
	case "id":
		userID, parseErr := uuid.Parse(queryValue)
		if parseErr != nil {
			SendErrorResponse(w,
				http.StatusBadRequest,
				ParseUUIDErrorMsg,
				parseErr)
			return
		}
		user, err = h.db.GetUserById(r.Context(), userID)
	case "email":
		user, err = h.db.GetUserByEmail(r.Context(), queryValue)
	default:
		user, err = h.db.GetUserByUsername(r.Context(), queryValue)
	}
	if err != nil {
		SendErrorResponse(w, http.StatusInternalServerError, CouldNotGetUserError, err)
		return
	}
	userRes := createUserResponse(user)
	SendJSONResponse(w, http.StatusOK, userRes)
}

// detectUserQueryType checks what query parameter to search for when retrieving a user.
// If multiple are passed in, it will return the first match. If none are found, an error
// will be returned for an invalid query type.
func detectUserQueryType(r *http.Request) (string, string, error) {
	queryTypes := []string{"id", "email", "username"}
	for _, queryType := range queryTypes {
		queryTypeValue := r.URL.Query().Get(queryType)
		if len(queryTypeValue) > 0 {
			return queryType, queryTypeValue, nil
		}
	}
	return "", "", errors.New("invalid user query type")
}
