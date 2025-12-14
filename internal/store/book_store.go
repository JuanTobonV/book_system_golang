package store

import (
	"database/sql"

	"github.com/JuanTobonV/book_system_golang/internal/model"
)

type IStore interface {
	GetAll() ([]*model.Book, error)
	GetById() (*model.Book, error)
	Create(book *model.Book) (*model.Book, error)
	Update(id int, libro *model.Book) (model.Book, error)
	Delete(id int) error
}

type store struct {
	db *sql.DB
}

func New(db *sql.DB) IStore { 
	return &store{db: db}
}

func (s *store) GetAll() ([]*model.Book, error) {
	q := `SELECT id, title, author FROM books`

	rows, err := s.db.Query(q)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var books []*model.Book

	for rows.Next() {
		var b *model.Book

		if err := rows.Scan(&b.ID, &b.Title, &b.Author); err != nil {
			return nil, err
		}

		books = append(books, b)
	}

	return books, nil
	
} 
