package book

import (
	"bytes"
	"encoding/json"

	elasticsearch "github.com/elastic/go-elasticsearch/v9"
)

type BookService struct {
	es *elasticsearch.Client
}

func NewBookService(es *elasticsearch.Client) *BookService {
	return &BookService{
		es: es,
	}
}

func (s *BookService) Create(b Book) (Book, error) {
	data, err := json.Marshal(b)
	if err != nil {
		return b, err
	}

	res, err := s.es.Index(
		"books",
		bytes.NewReader(data),
		s.es.Index.WithDocumentID(""),
		s.es.Index.WithRefresh("true"),
	)
	if err != nil {
		return b, err
	}
	defer res.Body.Close()

	var resp map[string]interface{}
	if err := json.NewDecoder(res.Body).Decode(&resp); err != nil {
		return b, err
	}

	if id, ok := resp["_id"].(string); ok {
		b.ID = id
	}

	return b, nil
}
