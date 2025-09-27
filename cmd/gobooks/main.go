package main

import (
	"fmt"
	"net/http"
	"os"

	"github.com/dsemenov12/gobooks/internal/book"
	"github.com/dsemenov12/gobooks/internal/handlers"
	elasticsearch "github.com/elastic/go-elasticsearch/v9"
	"github.com/labstack/echo/v4"
)

func main() {
	// TODO: вынести в конфиг
	esAddr := os.Getenv("ES_ADDRESS")
	if esAddr == "" {
		esAddr = "http://localhost:9200"
	}

	es, err := elasticsearch.NewClient(elasticsearch.Config{
		Addresses: []string{esAddr},
	})
	if err != nil {
		panic(fmt.Sprintf("Error creating ES client: %s", err))
	}

	bookService := book.NewBookService(es)
	bookHandler := handlers.NewBookHandler(bookService)

	e := echo.New()
	e.GET("/books", func(c echo.Context) error {
		return c.String(http.StatusOK, "Здесь будет список книг")
	})

	e.POST("/books", bookHandler.Create)

	e.Logger.Fatal(e.Start(":1323"))
}
