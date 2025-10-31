package todo

import (
	"sync"
)

type Books struct {
	books map[string]Library
	mtx   sync.RWMutex
}

func NewBooks() *Books {
	return &Books{
		books: make(map[string]Library),
	}
}

func (b *Books) AddBook(book Library) error {
	b.mtx.Lock()

	defer b.mtx.Unlock()

	if _, ok := b.books[book.Naming]; ok {
		return ErrLibraryAlreadyExists
	}
	b.books[book.Naming] = book
	return nil
}

func (b *Books) GetBook(name string) (Library, error) {
	b.mtx.RLock()

	defer b.mtx.RUnlock()
	book, ok := b.books[name]
	if !ok {
		return Library{}, ErrLibraryNotFound
	}
	return book, nil
}

func (b *Books) ListBooks() map[string]Library {
	b.mtx.RLock()

	defer b.mtx.RUnlock()
	tmp := make(map[string]Library)

	for k, v := range b.books {
		tmp[k] = v
	}
	return tmp
}

func (b *Books) ListNotCompliteBook() map[string]Library {
	b.mtx.RLock()

	defer b.mtx.RUnlock()
	notCompliteBook := make(map[string]Library)

	for name, book := range b.books {
		if !book.IsReading {
			notCompliteBook[name] = book
		}
	}
	return notCompliteBook
}

func (b *Books) CompleteBook(name string) (Library, error) {
	b.mtx.Lock()
	defer b.mtx.Unlock()

	book, ok := b.books[name]
	if !ok {
		return Library{}, ErrLibraryNotFound
	}
	book.Compleate()

	b.books[name] = book

	return b.books[name], nil
}

func (b *Books) UncompliteBook(names string) (Library, error) {
	b.mtx.Lock()

	defer b.mtx.Unlock()
	name, ok := b.books[names]
	if !ok {
		return Library{}, ErrLibraryNotFound
	}
	name.Uncomplete()
	b.books[names] = name
	return b.books[names], nil
}

func (b *Books) DeleteBook(name string) error {
	b.mtx.Lock()
	defer b.mtx.Unlock()

	_, ok := b.books[name]
	if !ok {
		return ErrLibraryNotFound
	}
	delete(b.books, name)

	return nil
}
