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

type Word struct {
	ID           int64          `json:"id"`
	Japan        string         `json:"japan"`
	Reading      string         `json:"reading"`
	Kana         string         `json:"kana"`
	Russian      string         `json:"russian"`
	English      string         `json:"english"`
	PartOfSpeech string         `json:"part_of_speech"`
	Level        string         `json:"level"`
	Tags         pq.StringArray `json:"tags"`
	CreatedAt    time.Time      `json:"-"`
	UpdatedAt    time.Time      `json:"-"`
}

type WordModel struct {
	DB *sql.DB
}

func ValidateWord(v *validator.Validator, word *Word) {
	v.Check(validator.NotBlack(word.Japan), "japan", "must be provided")
	v.Check(validator.NotBlack(word.Reading), "reading", "must be provided")
	v.Check(validator.NotBlack(word.Kana), "kana", "must be provided")
}

func (w WordModel) Insert(word *Word) error {

	query := `
		INSERT INTO words (
			japan, reading, kana, russian, english, part_of_speach, level, tags
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8
		) RETURNING id, created_at`

	args := []any{word.Japan, word.Reading, word.Kana, word.Russian, word.English, word.PartOfSpeech, word.Level, pq.Array(word.Tags)}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	return w.DB.QueryRowContext(ctx, query, args...).Scan(&word.ID, &word.CreatedAt)
}

func (w WordModel) Get(id int64) (*Word, error) {
	if id < 1 {
		return nil, ErrRecordNotFound
	}

	query := `
		SELECT id, japan, reading, kana, russian, english, part_of_speach, level, tags
		FROM words
		WHERE id = $1`

	var word Word

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := w.DB.QueryRowContext(ctx, query, id).Scan(
		&word.ID,
		&word.Japan,
		&word.Reading,
		&word.Kana,
		&word.Russian,
		&word.English,
		&word.PartOfSpeech,
		&word.Level,
		&word.Tags,
	)
	if err != nil {
		switch {
		case errors.Is(err, sql.ErrNoRows):
			return nil, ErrRecordNotFound
		default:
			return nil, err
		}
	}

	return &word, nil
}

func (w WordModel) GetAll(search string, filters Filters) ([]*Word, Metadata, error) {
	// where := []string{}
	// args := []any{}
	// argPros := 1

	// addLike := func(column, value string) {
	// 	if value != "" {
	// 		where = append(where, fmt.Sprintf("%s LIKE $%d", column, argPros))
	// 		args = append(args, "%"+value+"%")
	// 		argPros++
	// 	}
	// }

	// addLike("japan", japan)
	// addLike("kana", kana)
	// addLike("russian", russian)
	// addLike("english", english)

	query := fmt.Sprintf(`SELECT count(*) OVER(), id, japan, reading, kana, russian, english, part_of_speach, level, tags
		FROM words
		WHERE japan ILIKE $1 OR reading ILIKE $1 OR kana ILIKE $1 OR russian ILIKE $1 OR english ILIKE $1
		ORDER BY %s %s
		LIMIT $2 OFFSET $3`, filters.sortColumn(), filters.sortDirection())

	// query := `
	// 	SELECT count(*) OVER(), id, japan, reading, kana, russian, english, part_of_speach, level, tags
	// 	FROM words
	// `

	// if len(where) > 0 {
	// 	query += " WHERE " + strings.Join(where, " AND ")
	// }

	// query += fmt.Sprintf("  ORDER BY %s %s LIMIT %d OFFSET %d", filters.sortColumn(), filters.sortDirection(), filters.limit(), filters.offset())

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	args := []any{"%" + search + "%", filters.limit(), filters.offset()}
	rows, err := w.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, Metadata{}, err
	}
	defer rows.Close()

	totalRecords := 0
	dictionary := []*Word{}

	for rows.Next() {
		var word Word

		err := rows.Scan(
			&totalRecords,
			&word.ID,
			&word.Japan,
			&word.Reading,
			&word.Kana,
			&word.Russian,
			&word.English,
			&word.PartOfSpeech,
			&word.Level,
			&word.Tags,
		)

		if err != nil {
			return nil, Metadata{}, err
		}

		dictionary = append(dictionary, &word)
	}

	if err = rows.Err(); err != nil {
		return nil, Metadata{}, err
	}

	metadata := calculateMetadata(totalRecords, filters.Page, filters.PageSize)

	return dictionary, metadata, nil
}

func (w WordModel) Update(word *Word) error {
	query := `UPDATE words
		SET japan=$1, reading=$2, kana=$3, russian=$4, english=$5, part_of_speach=$6, level=$7, tags=$8
		WHERE id=$9
		RETURNING id`

	args := []any{
		word.Japan,
		word.Reading,
		word.Kana,
		word.Russian,
		word.English,
		word.PartOfSpeech,
		word.Level,
		word.Tags,
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := w.DB.QueryRowContext(ctx, query, args...).Scan(&word.ID)
	if err != nil {
		switch {
		case errors.Is(err, sql.ErrNoRows):
			return ErrRecordNotFound
		default:
			return err
		}
	}

	return nil
}

func (w WordModel) Delete(id int64) error {
	if id < 1 {
		return ErrRecordNotFound
	}

	query := `DELETE FROM words WHERE id = $1`

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	result, err := w.DB.ExecContext(ctx, query, id)
	if err != nil {
		return nil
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
