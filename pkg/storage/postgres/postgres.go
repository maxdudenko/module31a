package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"GoNews/pkg/storage"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Store struct {
	pool *pgxpool.Pool
}

func New(connString string) (*Store, error) {

	pool, err := pgxpool.New(context.Background(), connString)
	if err != nil {
		return nil, fmt.Errorf("pgxpool.New: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping postgres: %w", err)
	}

	return &Store{pool: pool}, nil
}

func (s *Store) Close() {
	if s.pool != nil {
		s.pool.Close()
	}
}

func (s *Store) Posts() ([]storage.Post, error) {

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	rows, err := s.pool.Query(ctx, `
		SELECT p.id, p.title, p.content, p.author_id, a.name, p.created_at
		FROM posts p
		LEFT JOIN authors a ON p.author_id = a.id
		ORDER BY p.created_at DESC, p.id DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var res []storage.Post
	for rows.Next() {
		var p storage.Post
	
		if err := rows.Scan(&p.ID, &p.Title, &p.Content, &p.AuthorID, &p.AuthorName, &p.CreatedAt); err != nil {
			return nil, err
		}
		res = append(res, p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return res, nil
}

func (s *Store) AddPost(p storage.Post) error {
	if p.Title == "" || p.Content == "" || p.AuthorID == 0 {
		return errors.New("title, content and author_id are required")
	}

	if p.CreatedAt == 0 {
		p.CreatedAt = time.Now().Unix()
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := s.pool.Exec(ctx, `
		INSERT INTO posts (author_id, title, content, created_at)
		VALUES ($1, $2, $3, $4)
	`, p.AuthorID, p.Title, p.Content, p.CreatedAt)
	if err != nil {
		return err
	}

	return nil
}

func (s *Store) UpdatePost(p storage.Post) error {
	if p.ID == 0 || p.Title == "" || p.Content == "" || p.AuthorID == 0 {
		return errors.New("id, title, content and author_id are required")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	ct, err := s.pool.Exec(ctx, `
		UPDATE posts
		SET title = $1, content = $2, author_id = $3
		WHERE id = $4
	`, p.Title, p.Content, p.AuthorID, p.ID)
	if err != nil {
		return err
	}

	if ct.RowsAffected() == 0 {
		return errors.New("no rows updated")
	}
	return nil
}

func (s *Store) DeletePost(p storage.Post) error {
	if p.ID == 0 {
		return errors.New("id is required")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	ct, err := s.pool.Exec(ctx, `DELETE FROM posts WHERE id = $1`, p.ID)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return errors.New("no rows deleted")
	}
	return nil
}