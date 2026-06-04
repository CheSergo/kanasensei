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

type Katakana struct {
	KatakanaID       int64     `json:"-"`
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

func ValidateKatakana(v *validator.Validator, katakana *Katakana) {
	v.Check(validator.NotBlack(katakana.Symbol), "symbol", "must be provided")
	v.Check(validator.MinChars(katakana.Symbol, 1), "symbol", "must be min 1 byte long")
	v.Check(validator.MaxChars(katakana.Symbol, 2), "symbol", "must not be more than 2 bytes long")

	v.Check(validator.NotBlack(katakana.Romaji), "romaji", "must be provided")
	v.Check(validator.MinChars(katakana.Romaji, 1), "romaji", "must be min 1 byte long")
	v.Check(validator.MaxChars(katakana.Romaji, 3), "romaji", "must not be more than 2 bytes long")

	v.Check(katakana.StrokeOrder != nil, "stroke_order", "must be provided")
	v.Check(len(katakana.StrokeOrder) > 0, "stroke_order", "must be min 1 stroke")

	v.Check(katakana.OrderNum > 0, "order_num", "must be higher then 0")
}

type KatakanaModel struct {
	DB *sql.DB
}

func (m KatakanaModel) Insert(katakana *Katakana) error {
	query := `INSERT INTO katakana (
			symbol, romaji, stroke_order, example, example_translate, audio, image, order_num, family
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9
		) RETURNING katanaka_id, created_at`

	args := []any{katakana.Symbol, katakana.Romaji, pq.Array(katakana.StrokeOrder), katakana.Example, katakana.ExampleTranslate, katakana.Audio, katakana.Image, katakana.OrderNum, katakana.Family}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	return m.DB.QueryRowContext(ctx, query, args...).Scan(&katakana.KatakanaID, &katakana.CreatedAt)
}

func (m KatakanaModel) Get(id int64) (*Katakana, error) {
	if id < 1 {
		return nil, ErrRecordNotFound
	}

	query := `
		SELECT katakana_id, symbol, romaji, stroke_order, example, example_translate, audio, image, order_num, family
		FROM katakana
		WHERE katakana_id = $1`

	var katakana Katakana

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := m.DB.QueryRowContext(ctx, query, id).Scan(
		&katakana.KatakanaID,
		&katakana.Symbol,
		&katakana.Romaji,
		pq.Array(&katakana.StrokeOrder),
		&katakana.Example,
		&katakana.ExampleTranslate,
		&katakana.Audio,
		&katakana.Image,
		&katakana.OrderNum,
		&katakana.Family,
	)
	if err != nil {
		switch {
		case errors.Is(err, sql.ErrNoRows):
			return nil, ErrRecordNotFound
		default:
			return nil, err
		}
	}

	return &katakana, nil
}

func (m KatakanaModel) GetAll(romaji string, filters Filters) ([]*Katakana, Metadata, error) {
	query := fmt.Sprintf(`SELECT count(*) OVER(), katakana_id, symbol, romaji, stroke_order, example, example_translate, audio, image, order_num, family
		FROM katakana
		WHERE romaji ILIKE $1
		ORDER BY %s %s
		LIMIT $2 OFFSET $3`, filters.sortColumn(), filters.sortDirection())

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	args := []any{"%" + romaji + "%", filters.limit(), filters.offset()}

	rows, err := m.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, Metadata{}, err
	}
	defer rows.Close()

	totalRecords := 0
	katakanaList := []*Katakana{}

	for rows.Next() {
		var katakana Katakana

		err := rows.Scan(
			&totalRecords,
			&katakana.KatakanaID,
			&katakana.Symbol,
			&katakana.Romaji,
			pq.Array(&katakana.StrokeOrder),
			&katakana.Example,
			&katakana.ExampleTranslate,
			&katakana.Audio,
			&katakana.Image,
			&katakana.OrderNum,
			&katakana.Family,
		)
		if err != nil {
			return nil, Metadata{}, err
		}

		katakanaList = append(katakanaList, &katakana)
	}

	if err = rows.Err(); err != nil {
		return nil, Metadata{}, err
	}

	metadata := calculateMetadata(totalRecords, filters.Page, filters.PageSize)

	return katakanaList, metadata, nil
}

func (m KatakanaModel) Update(katakana *Katakana) error {
	query := `UPDATE katakana
		SET symbol=$1, romaji=$2, stroke_order=$3, example=$4, example_translate=$5, audio=$6, image=$7, order_num=$8, family=$9
		WHERE katakana_id = $10
		RETURNING katakana_id`

	args := []any{
		katakana.Symbol,
		katakana.Romaji,
		pq.Array(katakana.StrokeOrder),
		katakana.Example,
		katakana.ExampleTranslate,
		katakana.Audio,
		katakana.Image,
		katakana.OrderNum,
		katakana.Family,
		katakana.KatakanaID,
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := m.DB.QueryRowContext(ctx, query, args...).Scan(&katakana.KatakanaID)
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

func (m KatakanaModel) Delete(id int64) error {
	if id < 1 {
		return ErrRecordNotFound
	}

	query := `DELETE FROM katakana WHERE katakana_id = $1`

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	result, err := m.DB.ExecContext(ctx, query, id)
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
