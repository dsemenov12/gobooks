package migrations

import (
	"fmt"
	"io"
	"strings"

	elasticsearch "github.com/elastic/go-elasticsearch/v9"
)

func init() {
	Register(Migration{
		ID: "001_create_books",
		Up: func(es *elasticsearch.Client) error {
			res, err := es.Indices.Exists([]string{"books"})
			if err != nil {
				return err
			}
			res.Body.Close()

			if res.StatusCode == 200 {
				return nil
			}

			mapping := `{
				"mappings": {
					"properties": {
						"title": {
							"type": "text",
							"fields": {
								"raw": { "type": "keyword" }
							}
						},
						"author": {
							"type": "text",
							"fields": {
								"raw": { "type": "keyword" }
							}
						},
						"year": { "type": "integer" },
						"description": { "type": "text" }
					}
				}
			}`
			res, err = es.Indices.Create("books", es.Indices.Create.WithBody(strings.NewReader(mapping)))
			if err != nil {
				return err
			}
			defer res.Body.Close()

			if res.IsError() {
				body, _ := io.ReadAll(res.Body)
				return fmt.Errorf("error creating index: %s", body)
			}

			return err
		},
		Down: func(es *elasticsearch.Client) error {
			_, err := es.Indices.Delete([]string{"books"})
			return err
		},
	})
}
