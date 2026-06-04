package data

import (
	"database/sql"
	"errors"
)

var (
	ErrRecordNotFound = errors.New("record not found")
	ErrEditConflict   = errors.New("edit conflict")
)

type Models struct {
	Collection  CollectionModel
	Hiragana    HiraganaModel
	Katakana    KatakanaModel
	Permissions PermissionModel
	Tokens      TokenModel
	Users       UserModel
	UserWords   UserWordModel
	Words       WordModel
}

func NewModel(db *sql.DB) Models {
	return Models{
		Collection:  CollectionModel{DB: db},
		Hiragana:    HiraganaModel{DB: db},
		Katakana:    KatakanaModel{DB: db},
		Permissions: PermissionModel{DB: db},
		Tokens:      TokenModel{DB: db},
		Users:       UserModel{DB: db},
		UserWords:   UserWordModel{DB: db},
		Words:       WordModel{DB: db},
	}
}
