package data

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

type UserWord struct {
	UserID    int64     `json:"user_id"`
	WordID    int64     `json:"word_id"`
	CreatedAt time.Time `json:"-"`
}

type UserWordModel struct {
	DB *sql.DB
}

func (m UserWordModel) InsertUserWord(userWord *UserWord) error {
	if userWord.UserID < 1 || userWord.WordID < 1 {
		return ErrRecordNotFound
	}

	query := `INSERT into user_words (
		user_id, word_id
	) VALUES ($1, $2)`

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	result, err := m.DB.ExecContext(ctx, query, userWord.UserID, userWord.WordID)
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

func (m UserWordModel) DeleteUserWord(user_id, word_id int64) error {
	if user_id < 1 || word_id < 1 {
		return ErrRecordNotFound
	}

	query := `DELETE FROM user_words WHERE user_id = $1 and word_id = $2`

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	result, err := m.DB.ExecContext(ctx, query, user_id, word_id)
	if err != nil {
		return nil
	}

	rowAffected, err := result.RowsAffected()
	if err != nil {
		return nil
	}

	if rowAffected == 0 {
		return ErrRecordNotFound
	}

	return nil
}

func (m UserWordModel) GetAllUserWord(search string, filters Filters, id int64) ([]*Word, Metadata, error) {
	if id < 1 {
		return nil, Metadata{}, ErrRecordNotFound
	}

	query := fmt.Sprintf(`SELECT COUNT(*) OVER(), w.id, w.japan, w.reading, w.kana, w.russian, w.english, w.part_of_speach, w.level, w.tags
	FROM user_words uw
	JOIN words w on uw.word_id = w.id
	WHERE uw.user_id = $1 AND (
		w.japan ILIKE $2 OR w.kana ILIKE $2 OR w.reading ILIKE $2 OR w.russian ILIKE $2 OR w.english ILIKE $2
	)
	ORDER BY %s %s LIMIT $3 OFFSET $4`, filters.sortColumn(), filters.sortDirection())

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	rows, err := m.DB.QueryContext(ctx, query, id, "%"+search+"%", filters.limit(), filters.offset())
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
