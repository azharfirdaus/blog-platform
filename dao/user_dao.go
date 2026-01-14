package dao

import (
	"github.com/azharfirdaus/blog-platform/model"
	"github.com/jmoiron/sqlx"
)

type UserRepository interface {
	GetByID(id int) (*model.User, error)
	GetByEmail(email string) (*model.User, error)
	Create(user *model.User) error
	Update(user *model.User) error
	Delete(id int) error
}

type UserMySQL struct {
	db *sqlx.DB
}

func NewUserMySQL(db *sqlx.DB) *UserMySQL {
	return &UserMySQL{db: db}
}

var _ UserRepository = (*UserMySQL)(nil)

func (u *UserMySQL) GetByID(id int) (*model.User, error) {
	query := `
		SELECT id, name, email, password_hash, created_at, updated_at
		FROM users
		WHERE id = ?
	`

	row := u.db.QueryRow(query, id)

	user := &model.User{}
	err := row.Scan(
		&user.ID,
		&user.Name,
		&user.Email,
		&user.PasswordHash,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return user, nil
}

func (u *UserMySQL) GetByEmail(email string) (*model.User, error) {
	query := `
		SELECT id, name, email, password_hash, created_at, updated_at
		FROM users
		WHERE email = ?
	`

	row := u.db.QueryRow(query, email)

	user := &model.User{}
	err := row.Scan(
		&user.ID,
		&user.Name,
		&user.Email,
		&user.PasswordHash,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return user, nil
}

func (u *UserMySQL) Create(user *model.User) error {
	query := `
		INSERT INTO users (name, email, password_hash)
		VALUES (?, ?, ?)
	`

	result, err := u.db.Exec(
		query,
		user.Name,
		user.Email,
		user.PasswordHash,
	)
	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}

	user.ID = int(id)
	return nil
}

func (u *UserMySQL) Update(user *model.User) error {
	query := `
		UPDATE users
		SET name = ?, email = ?, password_hash = ?
		WHERE id = ?
	`

	_, err := u.db.Exec(
		query,
		user.Name,
		user.Email,
		user.PasswordHash,
		user.ID,
	)

	return err
}

func (u *UserMySQL) Delete(id int) error {
	query := `DELETE FROM users WHERE id = ?`
	_, err := u.db.Exec(query, id)
	return err
}
