package main

import (
	"errors"
	"github.com/CheSergo/kanasensei/api/internal/data"
	"github.com/CheSergo/kanasensei/api/internal/validator"
	"net/http"
)

func (app *application) addToMyWordList(w http.ResponseWriter, r *http.Request) {
	user := app.contextGetUser(r)
	if user.IsAnonymousUser() {
		app.authenticationRequiredResponse(w, r)
		return
	}

	var input struct {
		WordID int64 `json:"word_id"`
	}

	err := app.readJSON(w, r, &input)
	if err != nil || input.WordID < 1 {
		app.badRequestResponse(w, r, err)
		return
	}

	word, err := app.models.Words.Get(input.WordID)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			app.notFoundResponse(w, r)
		default:
			app.serverErrorResponse(w, r, err)
		}
		return
	}

	userWord := &data.UserWord{
		UserID: user.UserID,
		WordID: word.ID,
	}

	err = app.models.UserWords.InsertUserWord(userWord)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	err = app.writeJSON(w, http.StatusCreated, envelope{"user_word": userWord}, nil)
	if err != nil {
		app.serverErrorResponse(w, r, err)
	}
}

func (app *application) showMyWordsList(w http.ResponseWriter, r *http.Request) {
	user := app.contextGetUser(r)
	if user.IsAnonymousUser() {
		app.authenticationRequiredResponse(w, r)
		return
	}

	var input struct {
		Search string
		data.Filters
	}

	v := validator.New()

	qs := r.URL.Query()

	input.Search = app.readString(qs, "search", "")

	input.Filters.Page = app.readInt(qs, "page", 1, v)
	input.Filters.PageSize = app.readInt(qs, "page_size", 20, v)

	input.Filters.Sort = app.readString(qs, "sort", "japan")
	input.Filters.SortSafelist = []string{"japan", "kana", "russian", "english", "-japan", "-kana", "-russian", "-english"}

	if data.ValidateFilters(v, input.Filters); !v.Valid() {
		app.failedValidationResponse(w, r, v.Errors)
		return
	}

	words, metadata, err := app.models.UserWords.GetAllUserWord(input.Search, input.Filters, user.UserID)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	err = app.writeJSON(w, http.StatusOK, envelope{"words": words, "metadata": metadata}, nil)
}

func (app *application) delFromMyWordList(w http.ResponseWriter, r *http.Request) {
	id, err := app.readIDParam(r)
	if err != nil {
		app.notFoundResponse(w, r)
		return
	}

	user := app.contextGetUser(r)

	err = app.models.UserWords.DeleteUserWord(user.UserID, id)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			app.notFoundResponse(w, r)
		default:
			app.serverErrorResponse(w, r, err)
		}
		return
	}

	err = app.writeJSON(w, http.StatusOK, envelope{"message": "word successfully deleted"}, nil)
	if err != nil {
		app.serverErrorResponse(w, r, err)
	}
}
