package main

import (
	"errors"
	"fmt"
	"github.com/CheSergo/kanasensei/api/internal/data"
	"github.com/CheSergo/kanasensei/api/internal/validator"
	"net/http"
)

func (app *application) createWordHandler(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Japan        string   `json:"japan"`
		Reading      string   `json:"reading"`
		Kana         string   `json:"kana"`
		Russian      string   `json:"russian"`
		English      string   `json:"english"`
		PartOfSpeech string   `json:"part_of_speech"`
		Level        string   `json:"level"`
		Tags         []string `json:"tags"`
	}

	err := app.readJSON(w, r, &input)
	if err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	word := &data.Word{
		Japan:        input.Japan,
		Reading:      input.Reading,
		Kana:         input.Kana,
		Russian:      input.Russian,
		English:      input.English,
		PartOfSpeech: input.PartOfSpeech,
		Level:        input.Level,
		Tags:         input.Tags,
	}

	v := validator.New()

	if data.ValidateWord(v, word); !v.Valid() {
		app.failedValidationResponse(w, r, v.Errors)
		return
	}

	err = app.models.Words.Insert(word)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	headers := make(http.Header)
	headers.Set("Location", fmt.Sprintf("/v1/words/%d", word.ID))

	err = app.writeJSON(w, http.StatusCreated, envelope{"word": word}, headers)
	if err != nil {
		app.serverErrorResponse(w, r, err)
	}
}

func (app *application) showWordHandler(w http.ResponseWriter, r *http.Request) {
	id, err := app.readIDParam(r)
	if err != nil {
		app.notFoundResponse(w, r)
		return
	}

	word, err := app.models.Words.Get(id)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			app.notFoundResponse(w, r)
		default:
			app.serverErrorResponse(w, r, err)
		}
		return
	}

	err = app.writeJSON(w, http.StatusOK, envelope{"word": word}, nil)
	if err != nil {
		app.serverErrorResponse(w, r, err)
	}
}

func (app *application) updateWordHandler(w http.ResponseWriter, r *http.Request) {
	id, err := app.readIDParam(r)
	if err != nil {
		app.notFoundResponse(w, r)
		return
	}

	word, err := app.models.Words.Get(id)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			app.notFoundResponse(w, r)
		default:
			app.serverErrorResponse(w, r, err)
		}
		return
	}

	var input struct {
		Japan        *string  `json:"japan"`
		Reading      *string  `json:"reading"`
		Kana         *string  `json:"kana"`
		Russian      *string  `json:"russian"`
		English      *string  `json:"english"`
		PartOfSpeech *string  `json:"part_of_speech"`
		Level        *string  `json:"level"`
		Tags         []string `json:"tags"`
	}

	err = app.readJSON(w, r, &input)
	if err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	if input.Japan != nil {
		word.Japan = *input.Japan
	}
	if input.Reading != nil {
		word.Reading = *input.Reading
	}
	if input.Kana != nil {
		word.Kana = *input.Kana
	}
	if input.Russian != nil {
		word.Russian = *input.Russian
	}
	if input.English != nil {
		word.English = *input.English
	}
	if input.PartOfSpeech != nil {
		word.PartOfSpeech = *input.PartOfSpeech
	}
	if input.Level != nil {
		word.Level = *input.Level
	}
	if input.Tags != nil {
		word.Tags = input.Tags
	}

	v := validator.New()

	if data.ValidateWord(v, word); !v.Valid() {
		app.failedValidationResponse(w, r, v.Errors)
		return
	}

	err = app.models.Words.Update(word)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrEditConflict):
			app.editConflictResponse(w, r)
		default:
			app.serverErrorResponse(w, r, err)
		}
		return
	}

	err = app.writeJSON(w, http.StatusOK, envelope{"word": word}, nil)
	if err != nil {
		app.serverErrorResponse(w, r, err)
	}
}

func (app *application) deleteWordHandler(w http.ResponseWriter, r *http.Request) {
	id, err := app.readIDParam(r)
	if err != nil {
		app.notFoundResponse(w, r)
		return
	}

	err = app.models.Words.Delete(id)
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

func (app *application) listWordsHandler(w http.ResponseWriter, r *http.Request) {
	var input struct {
		// Japan   string
		// Kana    string
		// Russian string
		// English string
		// Tags []string
		Search string
		data.Filters
	}

	v := validator.New()

	qs := r.URL.Query()

	// input.Japan = app.readString(qs, "japan", "")
	// input.Kana = app.readString(qs, "kana", "")
	// input.Russian = app.readString(qs, "russian", "")
	// input.English = app.readString(qs, "english", "")
	// input.Tags = app.readCSV(qs, "tags", []string{})
	input.Search = app.readString(qs, "search", "")
	input.Filters.Page = app.readInt(qs, "page", 1, v)
	input.Filters.PageSize = app.readInt(qs, "page_size", 20, v)

	input.Filters.Sort = app.readString(qs, "sort", "japan")
	input.Filters.SortSafelist = []string{"japan", "kana", "russian", "english", "-japan", "-kana", "-russian", "-english"}

	if data.ValidateFilters(v, input.Filters); !v.Valid() {
		app.failedValidationResponse(w, r, v.Errors)
		return
	}

	words, metadata, err := app.models.Words.GetAll(input.Search, input.Filters)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	err = app.writeJSON(w, http.StatusOK, envelope{"words": words, "metadata": metadata}, nil)
	if err != nil {
		app.serverErrorResponse(w, r, err)
	}
}
