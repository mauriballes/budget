package api

import (
	"encoding/json"
	"encoding/json/jsontext"
	"errors"
	"net/http"
	"strconv"

	"go.laravel.com/web"

	"app/internal/auth"
	"app/internal/ledger"
	"app/models"
)

func JSON(status int, value any) *web.Response {
	body, err := json.Marshal(value)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(jsontext.Value(body)).WithStatus(status)
}

func Error(status int, message string) *web.Response {
	return JSON(status, map[string]string{"error": message})
}

func Fail(err error) *web.Response {
	switch {
	case errors.Is(err, auth.ErrNotFound), errors.Is(err, ledger.ErrNotFound):
		return Error(http.StatusNotFound, "not found")
	case errors.Is(err, auth.ErrUnauthorized), errors.Is(err, auth.ErrInvalidLogin):
		return Error(http.StatusUnauthorized, err.Error())
	case errors.Is(err, auth.ErrForbidden):
		return Error(http.StatusForbidden, "forbidden")
	case errors.Is(err, auth.ErrPending):
		return Error(http.StatusForbidden, "pending approval")
	case errors.Is(err, auth.ErrRegistrationDisabled):
		return Error(http.StatusForbidden, err.Error())
	case errors.Is(err, auth.ErrRejected):
		return Error(http.StatusForbidden, "rejected")
	case errors.Is(err, auth.ErrSuspended):
		return Error(http.StatusForbidden, "suspended")
	case errors.Is(err, auth.ErrEmailTaken):
		return Error(http.StatusConflict, "email taken")
	case errors.Is(err, ledger.ErrConflict):
		return Error(http.StatusConflict, "conflict")
	default:
		return Error(http.StatusBadRequest, err.Error())
	}
}

func Bind[T any](r *web.Request) (T, *web.Response) {
	var body T
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		return body, Fail(err)
	}
	return body, nil
}

func pathID(r *web.Request) int64 {
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	return id
}

func budgetID(r *web.Request) int64 {
	return models.CurrentBudget(r).ID
}

func userID(r *web.Request) int64 {
	return models.CurrentUser(r).ID
}
