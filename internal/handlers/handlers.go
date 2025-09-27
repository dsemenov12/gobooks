package handlers

import (
	"net/http"

	"github.com/dsemenov12/gobooks/internal/book"
	"github.com/labstack/echo/v4"
)

type BookHandler struct {
	BookService *book.BookService
}

func NewBookHandler(s *book.BookService) *BookHandler {
	return &BookHandler{BookService: s}
}

func (h *BookHandler) Create(ctx echo.Context) error {
	var b book.Book
	if err := ctx.Bind(&b); err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}

	created, err := h.BookService.Create(b)
	if err != nil {
		return ctx.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return ctx.JSON(http.StatusCreated, created)
}
