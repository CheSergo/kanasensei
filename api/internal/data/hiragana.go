package data

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"github.com/CheSergo/kanasensei/api/internal/validator"
	"time"

	"github.com/lib/pq"
)

type Hiragana struct {
	HiraganaID       int64     `json:"-"`
	Symbol           string    `json:"symbol"`
	Romaji           string    `json:"romaji"`
	Family           string    `json:"family"`
	StrokeOrder      []string  `json:"stroke_order"`
	Example          string    `json:"example"`
	ExampleTranslate string    `json:"example_translate"`
	Audio            string    `json:"audio"`
	Image            string    `json:"image"`
	OrderNum         int16     `json:"order_num"`
	CreatedAt        time.Time `json:"-"`
}

func ValidateHiragana(v *validator.Validator, hiragana *Hiragana) {
	v.Check(validator.NotBlack(hiragana.Symbol), "symbol", "must be provided")
	v.Check(validator.MinChars(hiragana.Symbol, 1), "symbol", "must be min 1 byte long")
	v.Check(validator.MaxChars(hiragana.Symbol, 2), "symbol", "must not be more than 2 bytes long")

	v.Check(validator.NotBlack(hiragana.Romaji), "romaji", "must be provided")
	v.Check(validator.MinChars(hiragana.Romaji, 1), "romaji", "must be min 1 byte long")
	v.Check(validator.MaxChars(hiragana.Romaji, 3), "romaji", "must not be more than 2 bytes long")

	v.Check(hiragana.StrokeOrder != nil, "stroke_order", "must be provided")
	v.Check(len(hiragana.StrokeOrder) > 0, "stroke_order", "must be min 1 stroke")

	v.Check(hiragana.OrderNum > 0, "order_num", "must be higher then 0")
}

type HiraganaModel struct {
	DB *sql.DB
}

func (h HiraganaModel) Insert(hiragana *Hiragana) error {

	query := `
		INSERT INTO hiragana (
			symbol, romaji, stroke_order, example, example_translate, audio, image, order_num, family
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9
		) RETURNING hiragana_id, created_at`

	args := []any{hiragana.Symbol, hiragana.Romaji, pq.Array(hiragana.StrokeOrder), hiragana.Example, hiragana.ExampleTranslate, hiragana.Audio, hiragana.Image, hiragana.OrderNum, hiragana.Family}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	return h.DB.QueryRowContext(ctx, query, args...).Scan(&hiragana.HiraganaID, &hiragana.CreatedAt)
}

func (h HiraganaModel) Get(id int64) (*Hiragana, error) {
	if id < 1 {
		return nil, ErrRecordNotFound
	}

	query := `
		SELECT hiragana_id, symbol, romaji, stroke_order, example, example_translate, audio, image, order_num, family
		FROM hiragana
		WHERE hiragana_id = $1`

	var hiragana Hiragana

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := h.DB.QueryRowContext(ctx, query, id).Scan(
		&hiragana.HiraganaID,
		&hiragana.Symbol,
		&hiragana.Romaji,
		pq.Array(&hiragana.StrokeOrder),
		&hiragana.Example,
		&hiragana.ExampleTranslate,
		&hiragana.Audio,
		&hiragana.Image,
		&hiragana.OrderNum,
		&hiragana.Family,
	)
	if err != nil {
		switch {
		case errors.Is(err, sql.ErrNoRows):
			return nil, ErrRecordNotFound
		default:
			return nil, err
		}
	}

	return &hiragana, nil
}

func (h HiraganaModel) GetAll(romaji string, filters Filters) ([]*Hiragana, Metadata, error) {
	query := fmt.Sprintf(`SELECT count(*) OVER(), hiragana_id, symbol, romaji, stroke_order, example, example_translate, audio, image, order_num, family
		FROM hiragana
		WHERE romaji ILIKE $1
		ORDER BY %s %s
		LIMIT $2 OFFSET $3`, filters.sortColumn(), filters.sortDirection())
	// ORDER BY order_num`

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	args := []any{"%" + romaji + "%", filters.limit(), filters.offset()}

	rows, err := h.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, Metadata{}, err
	}
	defer rows.Close()

	totalRecords := 0
	alphabet := []*Hiragana{}

	for rows.Next() {
		var hiragana Hiragana

		err := rows.Scan(
			&totalRecords,
			&hiragana.HiraganaID,
			&hiragana.Symbol,
			&hiragana.Romaji,
			pq.Array(&hiragana.StrokeOrder),
			&hiragana.Example,
			&hiragana.ExampleTranslate,
			&hiragana.Audio,
			&hiragana.Image,
			&hiragana.OrderNum,
			&hiragana.Family,
		)

		if err != nil {
			return nil, Metadata{}, err
		}

		alphabet = append(alphabet, &hiragana)
	}

	if err = rows.Err(); err != nil {
		return nil, Metadata{}, err
	}

	metadata := calculateMetadata(totalRecords, filters.Page, filters.PageSize)

	return alphabet, metadata, nil
}

func (h HiraganaModel) Update(hiragana *Hiragana) error {
	query := `UPDATE hiragana
		SET symbol=$1, romaji=$2, stroke_order=$3, example=$4, example_translate=$5, audio=$6, image=$7, order_num=$8, family=$9
		WHERE hiragana_id = $10
		RETURNING hiragana_id`

	args := []any{
		hiragana.Symbol,
		hiragana.Romaji,
		pq.Array(hiragana.StrokeOrder),
		hiragana.Example,
		hiragana.ExampleTranslate,
		hiragana.Audio,
		hiragana.Image,
		hiragana.OrderNum,
		hiragana.Family,
		hiragana.HiraganaID,
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := h.DB.QueryRowContext(ctx, query, args...).Scan(&hiragana.HiraganaID)
	if err != nil {
		switch {
		case errors.Is(err, sql.ErrNoRows):
			return ErrEditConflict
		default:
			return err
		}
	}

	return nil
}

func (h HiraganaModel) Delete(id int64) error {
	if id < 1 {
		return ErrRecordNotFound
	}

	query := `DELETE FROM hiragana WHERE hiragana_id = $1`

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	result, err := h.DB.ExecContext(ctx, query, id)
	if err != nil {
		return err
	}

	rowAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowAffected == 0 {
		return ErrRecordNotFound
	}

	return nil
}
