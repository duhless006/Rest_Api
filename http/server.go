package http

import (
	"errors"
	"net/http"

	"github.com/gorilla/mux"
)

type HttpServer struct {
	httpHandlers *HttpHandlers
}

func NewHttpServer(httpHandler *HttpHandlers) *HttpServer {
	return &HttpServer{
		httpHandlers: httpHandler,
	}
}

func (s *HttpServer) StartServer() error {
	router := mux.NewRouter()

	router.Path("/books").Methods("GET").Queries("complete", "false").HandlerFunc(s.httpHandlers.HandleAllUncompleteBooks)

	router.Path("/books").Methods("POST").HandlerFunc(s.httpHandlers.HandleAddBooks)
	router.Path("/books/{name}").Methods("GET").HandlerFunc(s.httpHandlers.HandleGetBooks)
	router.Path("/books").Methods("GET").HandlerFunc(s.httpHandlers.HandleAllBooks)
	router.Path("/books/{name}").Methods("PATCH").HandlerFunc(s.httpHandlers.HandleCompleteBook)
	router.Path("/books/{name}").Methods("DELETE").HandlerFunc(s.httpHandlers.HandleDeleteBook)

	if err := http.ListenAndServe(":9091", router); err != nil {
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err

	}
	return nil

}
