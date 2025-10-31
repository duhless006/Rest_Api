package todo

import "errors"

var ErrLibraryNotFound = errors.New("library not found")
var ErrLibraryAlreadyExists = errors.New("library already exists")
