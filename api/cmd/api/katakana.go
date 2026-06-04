package main

import (
	"errors"
	"fmt"
	"github.com/CheSergo/kanasensei/api/internal/data"
	"github.com/CheSergo/kanasensei/api/internal/validator"
	"net/http"
)

func (app *application) createKatakanaHandler(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Symbol           string   `json:"symbol"`
		Romaji           string   `json:"romaji"`
		Family           string   `json:"family"`
		StrokeOrder      []string `json:"stroke_order"`
		Example          string   `json:"example"`
		ExampleTranslate string   `json:"example_translate"`
		Audio            string   `json:"audio"`
		Image            string   `json:"image"`
		OrderNum         int16    `json:"order_num"`
	}

	err := app.readJSON(w, r, &input)
	if err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	katakana := &data.Katakana{
		Symbol:           input.Symbol,
		Romaji:           input.Romaji,
		Family:           input.Family,
		StrokeOrder:      input.StrokeOrder,
		Example:          input.Example,
		ExampleTranslate: input.ExampleTranslate,
		Audio:            input.Audio,
		Image:            input.Image,
		OrderNum:         input.OrderNum,
	}

	v := validator.New()
	if data.ValidateKatakana(v, katakana); !v.Valid() {
		app.failedValidationResponse(w, r, v.Errors)
		return
	}

	err = app.models.Katakana.Insert(katakana)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	headers := make(http.Header)
	headers.Set("Location", fmt.Sprintf("/v1/katakana/%d", katakana.KatakanaID))

	err = app.writeJSON(w, http.StatusCreated, envelope{"katakana": katakana}, headers)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}
}

func (app *application) showKatakanaHandler(w http.ResponseWriter, r *http.Request) {
	id, err := app.readIDParam(r)
	if err != nil {
		app.notFoundResponse(w, r)
		return
	}

	katakana, err := app.models.Katakana.Get(id)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			app.notFoundResponse(w, r)
		default:
			app.serverErrorResponse(w, r, err)
		}
		return
	}

	err = app.writeJSON(w, http.StatusOK, envelope{"katakana": katakana}, nil)
	if err != nil {
		app.serverErrorResponse(w, r, err)
	}
}

func (app *application) updateKatakanaHandler(w http.ResponseWriter, r *http.Request) {
	id, err := app.readIDParam(r)
	if err != nil {
		app.notFoundResponse(w, r)
		return
	}

	katakana, err := app.models.Katakana.Get(id)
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
		Symbol           *string  `json:"symbol"`
		Romaji           *string  `json:"romaji"`
		Family           *string  `json:"family"`
		StrokeOrder      []string `json:"stroke_order"`
		Example          *string  `json:"example"`
		ExampleTranslate *string  `json:"example_translate"`
		Audio            *string  `json:"audio"`
		Image            *string  `json:"image"`
		OrderNum         *int16   `json:"order_num"`
	}

	err = app.readJSON(w, r, &input)
	if err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	if input.Symbol != nil {
		katakana.Symbol = *input.Symbol
	}
	if input.Romaji != nil {
		katakana.Romaji = *input.Romaji
	}
	if input.Family != nil {
		katakana.Family = *input.Family
	}
	if input.StrokeOrder != nil {
		katakana.StrokeOrder = input.StrokeOrder
	}
	if input.Example != nil {
		katakana.Example = *input.Example
	}
	if input.ExampleTranslate != nil {
		katakana.ExampleTranslate = *input.ExampleTranslate
	}
	if input.Audio != nil {
		katakana.Audio = *input.Audio
	}
	if input.Image != nil {
		katakana.Image = *input.Image
	}
	if input.OrderNum != nil {
		katakana.OrderNum = *input.OrderNum
	}

	v := validator.New()
	if data.ValidateKatakana(v, katakana); !v.Valid() {
		app.failedValidationResponse(w, r, v.Errors)
		return
	}

	err = app.models.Katakana.Update(katakana)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrEditConflict):
			app.editConflictResponse(w, r)
		default:
			app.serverErrorResponse(w, r, err)
		}
		return
	}

	err = app.writeJSON(w, http.StatusOK, envelope{"katakana": katakana}, nil)
	if err != nil {
		app.serverErrorResponse(w, r, err)
	}
}

func (app *application) deleteKatakanaHandler(w http.ResponseWriter, r *http.Request) {
	id, err := app.readIDParam(r)
	if err != nil {
		app.notFoundResponse(w, r)
		return
	}

	err = app.models.Katakana.Delete(id)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			app.notFoundResponse(w, r)
		default:
			app.serverErrorResponse(w, r, err)
		}
		return
	}

	err = app.writeJSON(w, http.StatusOK, envelope{"message": "katakana succesfully deleted"}, nil)
	if err != nil {
		app.serverErrorResponse(w, r, err)
	}
}

func (app *application) listKatakanaHandler(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Romaji string
		data.Filters
	}

	v := validator.New()

	qs := r.URL.Query()

	input.Romaji = app.readString(qs, "romaji", "")

	input.Filters.Page = app.readInt(qs, "page", 1, v)
	input.Filters.PageSize = app.readInt(qs, "page_size", 20, v)

	input.Filters.Sort = app.readString(qs, "sort", "order_num")
	input.Filters.SortSafelist = []string{"order_num", "romaji", "-order_num", "-romaji"}

	if data.ValidateFilters(v, input.Filters); !v.Valid() {
		app.failedValidationResponse(w, r, v.Errors)
		return
	}

	katakana, metadata, err := app.models.Katakana.GetAll(input.Romaji, input.Filters)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	err = app.writeJSON(w, http.StatusOK, envelope{"katakana": katakana, "metadata": metadata}, nil)
	if err != nil {
		app.serverErrorResponse(w, r, err)
	}
}
