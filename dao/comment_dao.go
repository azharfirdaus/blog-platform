package dao

import (
	"github.com/azharfirdaus/blog-platform/model"
	"github.com/jmoiron/sqlx"
)

type CommentRepository interface {
	GetByID(id int) (*model.Comment, error)
	GetByPostID(postID int) ([]model.Comment, error)
	Create(comment *model.Comment) error
	Update(comment *model.Comment) error
	Delete(id int) error
}

type CommentMySQL struct {
	db *sqlx.DB
}

func NewCommentMySQL(db *sqlx.DB) *CommentMySQL {
	return &CommentMySQL{db: db}
}

var _ CommentRepository = (*CommentMySQL)(nil)

// Create implements CommentRepository.
func (c *CommentMySQL) Create(comment *model.Comment) error {
	panic("unimplemented")
}

// Delete implements CommentRepository.
func (c *CommentMySQL) Delete(id int) error {
	panic("unimplemented")
}

// GetByID implements CommentRepository.
func (c *CommentMySQL) GetByID(id int) (*model.Comment, error) {
	panic("unimplemented")
}

// GetByPostID implements CommentRepository.
func (c *CommentMySQL) GetByPostID(postID int) ([]model.Comment, error) {
	panic("unimplemented")
}

// Update implements CommentRepository.
func (c *CommentMySQL) Update(comment *model.Comment) error {
	panic("unimplemented")
}
