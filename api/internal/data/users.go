package data

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"errors"
	"fmt"
	"github.com/CheSergo/kanasensei/api/internal/validator"
	"time"

	"github.com/lib/pq"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrDuplicateEmail = errors.New("duplicate email")
	AnonymousUser     = &User{}
)

type User struct {
	UserID       int64     `json:"id"`
	Username     string    `json:"username"`
	Email        string    `json:"email"`
	PasswordHash password  `json:"-"`
	Activated    bool      `json:"activated"`
	Version      int       `json:"-"`
	IsAdmin      bool      `json:"-"`
	CreatedAt    time.Time `json:"created_at"`
}

type password struct {
	plaintext *string
	hash      []byte
}

type UserModel struct {
	DB *sql.DB
}

func (u *User) IsAnonymousUser() bool {
	return u == AnonymousUser
}

func (p *password) Set(plaintextPassword string) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(plaintextPassword), 12)
	if err != nil {
		return err
	}

	p.plaintext = &plaintextPassword
	p.hash = hash

	return nil
}

func (p *password) Matches(plaintextPassword string) (bool, error) {
	err := bcrypt.CompareHashAndPassword(p.hash, []byte(plaintextPassword))
	if err != nil {
		switch {
		case errors.Is(err, bcrypt.ErrMismatchedHashAndPassword):
			return false, nil
		default:
			return false, err
		}
	}

	return true, nil
}

func ValidateEmail(v *validator.Validator, email string) {
	v.Check(email != "", "email", "must be provided")
	v.Check(validator.Matches(email, validator.EmailRX), "email", "must be a valid email address")
}

func ValidatePasswordPlaintext(v *validator.Validator, password string) {
	v.Check(password != "", "password", "must be provided")
	v.Check(len(password) >= 8, "password", "must be at least 8 bytes long")
	v.Check(len(password) <= 72, "password", "must not be more than 72 bytes long")
}

func ValidateUser(v *validator.Validator, user *User) {
	v.Check(user.Username != "", "username", "must be provided")
	v.Check(len(user.Username) <= 500, "username", "must not be more than 500 bytes long")

	ValidateEmail(v, user.Email)

	if user.PasswordHash.plaintext != nil {
		ValidatePasswordPlaintext(v, *user.PasswordHash.plaintext)
	}

	if user.PasswordHash.hash == nil {
		panic("missing password hash for user")
	}
}

func (m UserModel) Insert(user *User) error {
	query := `
		INSERT INTO users (username, email, password_hash, activated)
		VALUES ($1, $2, $3, $4)
		RETURNING user_id, created_at, version`

	args := []any{user.Username, user.Email, user.PasswordHash.hash, user.Activated}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := m.DB.QueryRowContext(ctx, query, args...).Scan(&user.UserID, &user.CreatedAt, &user.Version)
	if err != nil {
		switch {
		case err.Error() == `pq: duplicate key value violates unique constraint "users_email_key"`:
			return ErrDuplicateEmail
		default:
			return err
		}
	}

	return nil
}

func (m UserModel) GetByEmail(email string) (*User, error) {
	query := `
	SELECT user_id, username, email, password_hash, activated, version
	FROM users
	WHERE email = $1`

	var user User

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := m.DB.QueryRowContext(ctx, query, email).Scan(
		&user.UserID,
		&user.Username,
		&user.Email,
		&user.PasswordHash.hash,
		&user.Activated,
		&user.Version,
	)

	if err != nil {
		switch {
		case errors.Is(err, sql.ErrNoRows):
			return nil, ErrRecordNotFound
		default:
			return nil, err
		}
	}

	return &user, nil
}

func (m UserModel) Update(user *User) error {
	query := `
	UPDATE users
	SET username=$1, email=$2, password_hash=$3, activated=$4, version=version + 1
	WHERE user_id = $5 AND version=$6
	RETURNING version`

	args := []any{
		user.Username,
		user.Email,
		user.PasswordHash.hash,
		user.Activated,
		user.UserID,
		user.Version,
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := m.DB.QueryRowContext(ctx, query, args...).Scan(&user.Version)
	if err != nil {
		switch {
		case err.Error() == `pq: duplicate key value violates unique constraint "users_email_key"`:
			return ErrDuplicateEmail
		case errors.Is(err, sql.ErrNoRows):
			return ErrEditConflict
		default:
			return err
		}
	}

	return nil
}

func (m UserModel) GetForToken(tokenScope, TokenPlaintext string) (*User, error) {
	tokenHash := sha256.Sum256([]byte(TokenPlaintext))

	query := `
		SELECT users.user_id, users.username, users.email, users.password_hash, users.activated, users.version, users.is_admin, users.created_at
		FROM users
		INNER JOIN tokens
		ON users.user_id = tokens.user_id
		WHERE tokens.hash = $1
		AND tokens.scope = $2
		AND tokens.expiry > $3`

	args := []any{tokenHash[:], tokenScope, time.Now()}

	var user User

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := m.DB.QueryRowContext(ctx, query, args...).Scan(
		&user.UserID,
		&user.Username,
		&user.Email,
		&user.PasswordHash.hash,
		&user.Activated,
		&user.Version,
		&user.IsAdmin,
		&user.CreatedAt,
	)
	if err != nil {
		switch {
		case errors.Is(err, sql.ErrNoRows):
			return nil, ErrRecordNotFound
		default:
			return nil, err
		}
	}

	return &user, nil
}

func (m UserModel) GetAll(username string, email string, filters Filters) ([]*User, Metadata, error) {
	query := fmt.Sprintf(`SELECT count(*) OVER(), user_id, username, email
		FROM users
		WHERE username LIKE $1 OR email LIKE $2
		ORDER BY %s %s
		LIMIT $3 OFFSET $4`, filters.sortColumn(), filters.sortDirection())

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	args := []any{"%" + username + "%", "%" + email + "%", filters.limit(), filters.offset()}

	rows, err := m.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, Metadata{}, err
	}
	defer rows.Close()

	totalRecords := 0
	users := []*User{}

	for rows.Next() {
		var user User

		err := rows.Scan(
			&totalRecords,
			&user.UserID,
			&user.Username,
			&user.Email,
		)

		if err != nil {
			return nil, Metadata{}, err
		}

		users = append(users, &user)
	}

	if err = rows.Err(); err != nil {
		return nil, Metadata{}, err
	}

	metadata := calculateMetadata(totalRecords, filters.Page, filters.PageSize)

	return users, metadata, nil
}

type UserPermissionRow struct {
	Username     string
	Email        string
	PermissionID int64
	Code         string
}

func (m UserModel) GetUserPermissions(email string) (Permissions, error) {
	query := `SELECT p.code FROM users u
		INNER JOIN users_permissions up ON u.user_id = up.user_id
		INNER JOIN permissions p ON up.permission_id = p.id
		WHERE u.email = $1
		ORDER BY p.code`

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	rows, err := m.DB.QueryContext(ctx, query, email)
	if err != nil {
		return nil, err
	}

	var permissions Permissions
	for rows.Next() {
		var permission string
		if err := rows.Scan(&permission); err != nil {
			return nil, err
		}

		permissions = append(permissions, permission)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return permissions, nil
}

func (m UserModel) SyncPermissionsByEmail(ctx context.Context, email string, perms *Permissions) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	tx, err := m.DB.BeginTx(ctx, nil)
	if err != nil {
		return "", err
	}
	defer tx.Rollback()

	// 1) user_id
	var userID int64
	var username string

	query_1 := `SELECT user_id, username FROM users WHERE email = $1`

	err = tx.QueryRowContext(ctx, query_1, email).Scan(&userID, &username)
	if err != nil {
		return "", err
	}

	// 2) code -> permission_id
	permissionIDs := make([]int64, 0, len(*perms))
	for _, code := range *perms {
		var id int64
		query_2 := `SELECT id FROM permissions WHERE code = $1`
		err = tx.QueryRowContext(ctx, query_2, code).Scan(&id)
		if err != nil {
			return "", err
		}
		permissionIDs = append(permissionIDs, id)
	}

	// 3) Delete лишние
	if len(*perms) == 0 {
		del_query := `DELETE FROM users_permissions WHERE user_id = $1`
		_, err := tx.ExecContext(ctx, del_query, userID)
		if err != nil {
			return "", err
		}
	} else {
		args := []any{userID, pq.Array(permissionIDs)}
		query_3 := `DELETE FROM users_permissions
			WHERE user_id = $1 	AND NOT (permission_id = ANY($2))`

		_, err := tx.ExecContext(ctx, query_3, args...)
		if err != nil {
			return "", err
		}
	}

	// 4) INSERT недостающих (без дублей)
	for _, perm_id := range permissionIDs {
		query := `INSERT INTO users_permissions (user_id, permission_id)
			VALUES ($1, $2)
			ON CONFLICT DO NOTHING`
		agrs := []any{userID, perm_id}
		_, err := tx.ExecContext(ctx, query, agrs...)
		if err != nil {
			return "", err
		}
	}

	if err := tx.Commit(); err != nil {
		return "", err
	}

	return username, nil
}
