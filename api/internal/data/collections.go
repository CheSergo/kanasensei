package data

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"github.com/CheSergo/kanasensei/api/internal/validator"
	"time"
)

type Collection struct {
	CollectionID int64     `json:"collection_id"`
	UserID       int64     `json:"-"`
	Name         string    `json:"name"`
	Description  string    `json:"description"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type CollectionWord struct {
	CollectionID int64     `json:"collection_id"`
	WordID       int64     `json:"word_id"`
	AddedAt      time.Time `json:"added_at"`
}

func ValidateCollection(v *validator.Validator, collection *Collection) {
	v.Check(validator.NotBlack(collection.Name), "name", "must be provided")
	v.Check(validator.MaxChars(collection.Name, 200), "name", "must not be more than 200 bytes long")
}

type CollectionModel struct {
	DB *sql.DB
}

func (m CollectionModel) Insert(user_id int64, collection *Collection) error {
	if user_id < 1 {
		return ErrRecordNotFound
	}

	query := `INSERT INTO collections (
		user_id, name, description
	) VALUES (
		$1, $2, $3
	) RETURNING collection_id, created_at`

	args := []any{user_id, collection.Name, collection.Description}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	return m.DB.QueryRowContext(ctx, query, args...).Scan(&collection.CollectionID, &collection.CreatedAt)
}

func (m CollectionModel) Get(user_id, collection_id int64) (*Collection, error) {
	if user_id < 1 || collection_id < 1 {
		return nil, ErrRecordNotFound
	}

	query := `SELECT collection_id, name, description
				FROM collections
				WHERE user_id = $1 AND collection_id = $2`

	var collection Collection

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := m.DB.QueryRowContext(ctx, query, user_id, collection_id).Scan(
		&collection.CollectionID,
		&collection.Name,
		&collection.Description,
	)

	if err != nil {
		switch {
		case errors.Is(err, sql.ErrNoRows):
			return nil, ErrRecordNotFound
		default:
			return nil, err
		}
	}

	return &collection, nil
}

func (m CollectionModel) GetAll(user_id int64, filters Filters) ([]*Collection, Metadata, error) {
	if user_id < 1 {
		return nil, Metadata{}, ErrRecordNotFound
	}

	query := fmt.Sprintf(`SELECT count(*) OVER(), collection_id, name, description, created_at, updated_at
		FROM collections
		WHERE user_id = $1
		ORDER BY %s %s
		LIMIT $2 OFFSET $3`, filters.sortColumn(), filters.sortDirection())

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	args := []any{user_id, filters.limit(), filters.offset()}

	rows, err := m.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, Metadata{}, err
	}
	defer rows.Close()

	totalRecords := 0
	collections := []*Collection{}

	for rows.Next() {
		var collection Collection

		err := rows.Scan(
			&totalRecords,
			&collection.CollectionID,
			&collection.Name,
			&collection.Description,
			&collection.CreatedAt,
			&collection.UpdatedAt,
		)

		if err != nil {
			return nil, Metadata{}, err
		}

		collections = append(collections, &collection)
	}

	if err = rows.Err(); err != nil {
		return nil, Metadata{}, err
	}

	metadata := calculateMetadata(totalRecords, filters.Page, filters.PageSize)

	return collections, metadata, nil
}

func (m CollectionModel) Update(collection *Collection) error {
	query := `UPDATE collections
		SET name=$1, description=$2, updated_at=$3
		WHERE collection_id=$4
		RETURNING updated_at`

	args := []any{collection.Name, collection.Description, time.Now(), collection.CollectionID}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := m.DB.QueryRowContext(ctx, query, args...).Scan(&collection.UpdatedAt)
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

func (m CollectionModel) Delete(user_id, collection_id int64) error {
	if collection_id < 1 {
		return ErrRecordNotFound
	}

	query := `DELETE FROM collections WHERE user_id = $1 AND collection_id = $2`

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	reesult, err := m.DB.ExecContext(ctx, query, user_id, collection_id)
	if err != nil {
		return err
	}

	rowAffected, err := reesult.RowsAffected()
	if err != nil {
		return err
	}

	if rowAffected == 0 {
		return ErrRecordNotFound
	}

	return nil
}

func (m CollectionModel) AddWordToCollection(collection_id, word_id int64) error {
	query := `INSERT INTO collection_words (collection_id, word_id)
		VALUES ($1, $2)`

	args := []any{collection_id, word_id}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	result, err := m.DB.ExecContext(ctx, query, args...)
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

func (m CollectionModel) GetAllCollectionWords(collection_id int64, kata string, filters Filters) ([]*Word, Metadata, error) {
	if collection_id < 1 {
		return nil, Metadata{}, ErrRecordNotFound
	}

	query := fmt.Sprintf(`SELECT Count(*) OVER(), id, japan, reading, kana, russian, english, part_of_speach, level, tags
		FROM words w
		JOIN collection_words cd on cd.word_id = w.id
		WHERE cd.collection_id = $1
		ORDER BY %s %s
		LIMIT $2 OFFSET $3`, filters.sortColumn(), filters.sortDirection())

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	args := []any{collection_id, filters.limit(), filters.offset()}

	rows, err := m.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, Metadata{}, err
	}
	defer rows.Close()

	totalRecords := 0
	words := []*Word{}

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

		words = append(words, &word)
	}

	if err = rows.Err(); err != nil {
		return nil, Metadata{}, err
	}

	metadata := calculateMetadata(totalRecords, filters.Page, filters.PageSize)

	return words, metadata, nil
}
