package memdb

import (
	"errors"
	"sync"

	"GoNews/pkg/storage"
)

type Store struct{}

var nextID = len(posts) + 1

var mu sync.Mutex

func New() *Store {
	return &Store{}
}

func (s *Store) Posts() ([]storage.Post, error) {
	mu.Lock()
	defer mu.Unlock()

	out := make([]storage.Post, len(posts))
	copy(out, posts)
	return out, nil
}

func (s *Store) AddPost(p storage.Post) error {
	mu.Lock()
	defer mu.Unlock()

	p.ID = nextID
	nextID++
	posts = append(posts, p)
	return nil
}

func (s *Store) UpdatePost(p storage.Post) error {
	mu.Lock()
	defer mu.Unlock()

	for i := range posts {
		if posts[i].ID == p.ID {
			posts[i] = p
			return nil
		}
	}
	return errors.New("post not found")
}

func (s *Store) DeletePost(p storage.Post) error {
	mu.Lock()
	defer mu.Unlock()

	for i := range posts {
		if posts[i].ID == p.ID {
			posts = append(posts[:i], posts[i+1:]...)
			return nil
		}
	}
	return errors.New("post not found")
}

var posts = []storage.Post{
	{
		ID:      1,
		Title:   "Effective Go",
		Content: "Go is a new language. Although it borrows ideas from existing languages, it has unusual properties ...",
	},
	{
		ID:      2,
		Title:   "The Go Memory Model",
		Content: "The Go memory model specifies the conditions under which reads of a variable in one goroutine ...",
	},
}