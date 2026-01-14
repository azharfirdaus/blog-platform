package model

import "time"

type Comment struct {
	ID        int       `db:"id"`
	PostID    int       `db:"post_id"`
	Author    string    `db:"author_name"`
	Content   string    `db:"content"`
	CreatedAt time.Time `db:"created_at"`
}
