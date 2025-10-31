package main

import (
	"fmt"
	"restApi/http"
	"restApi/todo"
)

func main() {
	todoBook := todo.NewBooks()
	httpHandlers := http.NewHttpHandlers(todoBook)
	httpServer := http.NewHttpServer(httpHandlers)

	if err := httpServer.StartServer(); err != nil {
		fmt.Println("failed to start http server:", err)
	}
}
