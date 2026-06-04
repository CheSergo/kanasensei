package main

import (
	"github.com/CheSergo/kanasensei/api/internal/data"
	"github.com/CheSergo/kanasensei/api/internal/validator"
	"net/http"
)

func (app *application) getUserPermissionsHandler(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Email string `json:"email"`
	}

	err := app.readJSON(w, r, &input)
	if err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	email := input.Email

	v := validator.New()
	data.ValidateEmail(v, email)
	if !v.Valid() {
		app.failedValidationResponse(w, r, v.Errors)
		return
	}

	permissions, err := app.models.Users.GetUserPermissions(email)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	envelope := envelope{
		"email":       email,
		"permissions": permissions,
	}

	err = app.writeJSON(w, http.StatusOK, envelope, nil)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}
}

func (app *application) updateUserPermissionsHandler(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Permissions data.Permissions `json:"permissions"`
		Email       string           `json:"email"`
	}

	err := app.readJSON(w, r, &input)
	if err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	permissions := &input.Permissions
	email := input.Email

	v := validator.New()
	v.Check(len(*permissions) > 0, "permissions", "must be min 1 permission")
	data.ValidateEmail(v, email)

	if !v.Valid() {
		app.failedValidationResponse(w, r, v.Errors)
		return
	}

	user, err := app.models.Users.SyncPermissionsByEmail(r.Context(), email, permissions)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	envelope := envelope{
		"user":        user,
		"permissions": input.Permissions,
	}
	err = app.writeJSON(w, http.StatusOK, envelope, nil)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}
}

func (app *application) listPermissionsHandler(w http.ResponseWriter, r *http.Request) {
	var input struct {
		data.Filters
	}

	v := validator.New()

	qs := r.URL.Query()

	input.Filters.Page = app.readInt(qs, "page", 1, v)
	input.Filters.PageSize = app.readInt(qs, "page_size", 20, v)

	input.Filters.Sort = app.readString(qs, "sort", "code")
	input.Filters.SortSafelist = []string{"code", "-code"}

	if data.ValidateFilters(v, input.Filters); !v.Valid() {
		app.failedValidationResponse(w, r, v.Errors)
		return
	}

	permissions, metadata, err := app.models.Permissions.GetAll(input.Filters)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	err = app.writeJSON(w, http.StatusOK, envelope{"permissions": permissions, "metadata": metadata}, nil)
	if err != nil {
		app.serverErrorResponse(w, r, err)
	}
}
