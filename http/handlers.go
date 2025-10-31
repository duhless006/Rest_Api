package http

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"restApi/todo"
	"time"

	"github.com/gorilla/mux"
)

type HttpHandlers struct {
	todoBooks *todo.Books
}

func NewHttpHandlers(todoBooks *todo.Books) *HttpHandlers {
	return &HttpHandlers{
		todoBooks: todoBooks,
	}
}

/*
patern: /books
method: POST
info: JSON in http request body


succeed:
	-stcode: 201 created
	-responce body: JSON represent add book

failed:
	- stcode: 400, 409, 500, ...
	-responce body: JSON with error + time
*/

func (h *HttpHandlers) HandleAddBooks(w http.ResponseWriter, r *http.Request) {
	var bookDto BookDTO

	if err := json.NewDecoder(r.Body).Decode(&bookDto); err != nil {
		errDto := ErrorDTO{
			Massage: err.Error(),
			Time:    time.Now(),
		}
		http.Error(w, errDto.ToString(), http.StatusBadRequest)
		return
	}

	if err := bookDto.ValideteForAdd(); err != nil {
		errDto := ErrorDTO{
			Massage: err.Error(),
			Time:    time.Now(),
		}
		http.Error(w, errDto.ToString(), http.StatusBadRequest)
		return
	}

	todoBook := todo.NewBook(bookDto.Name, bookDto.Autor, bookDto.CountList)
	if err := h.todoBooks.AddBook(todoBook); err != nil {
		errDto := ErrorDTO{
			Massage: err.Error(),
			Time:    time.Now(),
		}
		if errors.Is(err, todo.ErrLibraryAlreadyExists) {
			http.Error(w, errDto.ToString(), http.StatusConflict)
		} else {
			http.Error(w, errDto.ToString(), http.StatusInternalServerError)
		}
		return
	}

	b, err := json.MarshalIndent(todoBook, "", "    ")
	if err != nil {
		log.Fatal(err)
	}
	w.WriteHeader(http.StatusCreated)
	if _, err := w.Write(b); err != nil {
		fmt.Println("failed to write http response:", err)
		return
	}

}

/*
patern: /books/name
method: Get
info: pattern


succeed:
	-stcode: 200 ok
	-responce body: JSON represent found book

failed:
	- stcode: 400, 409, 500, ...
	-responce body: JSON with error + time
*/

func (h *HttpHandlers) HandleGetBooks(w http.ResponseWriter, r *http.Request) {
	//проверка не нужна так как если у нас вызвался хендлер значит есть паттерн
	name := mux.Vars(r)["name"]

	book, err := h.todoBooks.GetBook(name)
	if err != nil {
		errDto := ErrorDTO{
			Massage: err.Error(),
			Time:    time.Now(),
		}
		if errors.Is(err, todo.ErrLibraryNotFound) {
			http.Error(w, errDto.ToString(), http.StatusNotFound)
		} else {
			http.Error(w, errDto.ToString(), http.StatusInternalServerError)
		}
		return
	}
	b, err := json.MarshalIndent(book, "", "    ")
	if err != nil {
		log.Fatal(err)
	}
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write(b); err != nil {
		fmt.Println("failed to write http response:", err)
		return
	}

}

/*
patern: /books
method: Get
info: pattern


succeed:
	-stcode: 200 ok
	-responce body: JSON represent found book

failed:
	- stcode: 400,  500, ...
	-responce body: JSON with error + time
*/

func (h *HttpHandlers) HandleAllBooks(w http.ResponseWriter, r *http.Request) {
	books := h.todoBooks.ListBooks()

	b, err := json.MarshalIndent(books, "", "    ")
	if err != nil {
		log.Fatal(err)
	}

	w.WriteHeader(http.StatusOK)
	if _, err := w.Write(b); err != nil {
		fmt.Println("failed to write http responce:", err)
		return
	}
}

/*
patern: /books?complete=false
method: Get
info: query params


succeed:
	-stcode: 200 ok
	-responce body: JSON represent found book

failed:
	- stcode: 400,  500, ...
	-responce body: JSON with error + time
*/

func (h *HttpHandlers) HandleAllUncompleteBooks(w http.ResponseWriter, r *http.Request) {
	uncomplete := h.todoBooks.ListNotCompliteBook()
	b, err := json.MarshalIndent(uncomplete, "", "    ")
	if err != nil {
		log.Fatal(err)
	}
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write(b); err != nil {
		fmt.Println("failed to write http responce:", err)
		return
	}
}

/*
patern: /books/{name}
method: GET
info: pattern + JSON in represent body


succeed:
	-stcode: 200 ok
	-responce body: JSON represent changed book

failed:
	- stcode: 400, 409, 500, ...
	-responce body: JSON with error + time
*/

func (h *HttpHandlers) HandleCompleteBook(w http.ResponseWriter, r *http.Request) {
	var completeDto CompleteBookDTO

	if err := json.NewDecoder(r.Body).Decode(&completeDto); err != nil {
		errorDto := ErrorDTO{
			Massage: err.Error(),
			Time:    time.Now(),
		}

		http.Error(w, errorDto.ToString(), http.StatusBadRequest)
		return
	}

	name := mux.Vars(r)["name"]

	var (
		changedBooks todo.Library
		err          error
	)

	if completeDto.Complete {
		changedBooks, err = h.todoBooks.CompleteBook(name)
	} else {
		changedBooks, err = h.todoBooks.UncompliteBook(name)
	}
	if err != nil {
		errDto := ErrorDTO{
			Massage: err.Error(),
			Time:    time.Now(),
		}

		if errors.Is(err, todo.ErrLibraryNotFound) {
			http.Error(w, errDto.ToString(), http.StatusNotFound)
		} else {
			http.Error(w, errDto.ToString(), http.StatusInternalServerError)
		}
		return

	}
	w.Header().Set("Content-Type", "application/json")
	b, err := json.MarshalIndent(changedBooks, "", "    ")
	if err != nil {
		log.Fatal(err)
	}

	w.WriteHeader(http.StatusOK)
	if _, err := w.Write(b); err != nil {
		fmt.Println("failed to write http response:", err)
		return
	}
}

/*
patern: /books/{name}
method: DELETE
info: pattern


succeed:
	-stcode: 204 no content
	-responce body: -

failed:
	- stcode: 400, 404, 500, ...
	-responce body: JSON with error + time
*/

func (h *HttpHandlers) HandleDeleteBook(w http.ResponseWriter, r *http.Request) {
	name := mux.Vars(r)["name"]

	if err := h.todoBooks.DeleteBook(name); err != nil {
		errDto := ErrorDTO{
			Massage: err.Error(),
			Time:    time.Now(),
		}

		if errors.Is(err, todo.ErrLibraryNotFound) {
			http.Error(w, errDto.ToString(), http.StatusNotFound)
		} else {
			http.Error(w, errDto.ToString(), http.StatusInternalServerError)
		}
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
