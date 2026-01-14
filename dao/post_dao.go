package dao

import (
	"github.com/azharfirdaus/blog-platform/model"
	"github.com/jmoiron/sqlx"
)

type PostRepository interface {
	GetByID(id int, authorID int) (*model.Post, error)
	GetByAuthorID(authorID, limit, offset int) ([]model.Post, error)
	Create(post *model.Post) error
	Update(post *model.Post) error
	Delete(id int, authorID int) error
}

type PostMySQL struct {
	db *sqlx.DB
}

func NewPostMySQL(db *sqlx.DB) *PostMySQL {
	return &PostMySQL{db: db}
}

var _ PostRepository = (*PostMySQL)(nil)

func (p *PostMySQL) GetByID(id int, authorID int) (*model.Post, error) {
	var post model.Post

	query := `
		SELECT id, title, content, author_id, created_at, updated_at
		FROM posts
		WHERE id = ? AND author_id = ?
	`

	err := p.db.Get(&post, query, id, authorID)
	if err != nil {
		return nil, err
	}

	return &post, nil
}

func (p *PostMySQL) GetByAuthorID(authorID, limit, offset int) ([]model.Post, error) {
	var posts []model.Post

	query := `
        SELECT id, title, content, author_id, created_at, updated_at
        FROM posts
        WHERE author_id = ?
        ORDER BY created_at DESC
        LIMIT ? OFFSET ?
    `

	err := p.db.Select(&posts, query, authorID, limit, offset)
	if err != nil {
		return nil, err
	}

	return posts, nil
}

func (p *PostMySQL) Create(post *model.Post) error {
	query := `
		INSERT INTO posts (title, content, author_id)
		VALUES (:title, :content, :author_id)
	`

	result, err := p.db.NamedExec(query, post)
	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}

	post.ID = int(id)
	return nil
}

func (p *PostMySQL) Update(post *model.Post) error {
	query := `
		UPDATE posts
		SET title = :title,
		    content = :content
		WHERE id = :id AND author_id = :author_id
	`

	_, err := p.db.NamedExec(query, post)
	return err
}

func (p *PostMySQL) Delete(id int, authorID int) error {
	query := `
		DELETE FROM posts
		WHERE id = ? AND author_id = ?
	`

	_, err := p.db.Exec(query, id, authorID)
	return err
}
