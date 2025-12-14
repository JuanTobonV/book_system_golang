package service

import (
	"errors"
	"fmt"

	"github.com/JuanTobonV/book_system_golang/internal/model"
	"github.com/JuanTobonV/book_system_golang/internal/store"
)

type Logger interface {
	Log(msg , error string)
}

type Service struct {
	store store.IStore
	logger Logger
}

func New(s store.IStore) *Service {
    srv := &Service{
        store: s,
    }
    srv.logger = srv
    return srv
}

func (s *Service) Log(msg, error string) {
	fmt.Println(msg, error)
}

func (s *Service) GetAllBook() ([]*model.Book, error) {
	s.logger.Log("Getting you all the books!", "")

	books, err := s.store.GetAll()

	if err != nil {
		s.logger.Log("El error es %v\n", err.Error())
		return nil, err
	}

	return books, nil
}

func (s *Service) GetBookById(id int) (*model.Book, error){
	return s.store.GetById(id)
}

func (s *Service) CreateBook(book model.Book) (*model.Book, error) {
	if book.Title == "" {
		return nil, errors.New("Title is needed")
	}

	return s.store.Create(&book)
}

func (s *Service) UpdateBook(id int, book model.Book) (*model.Book, error) {
	if book.Title == "" {
		return  nil, errors.New("Title is needed")
	}

	return s.store.Update(id, &book)
}

func (s *Service) RemoveBook(id int) ( error) {
	return s.store.Delete(id)
}
