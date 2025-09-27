package main

import (
	"log"
	"os"

	"github.com/dsemenov12/gobooks/migrations"
	elasticsearch "github.com/elastic/go-elasticsearch/v9"
)

func main() {
	esAddr := os.Getenv("ES_ADDRESS")
	if esAddr == "" {
		esAddr = "http://localhost:9200"
	}

	es, err := elasticsearch.NewClient(elasticsearch.Config{
		Addresses: []string{esAddr},
	})
	if err != nil {
		log.Fatalf("Error creating ES client: %s", err)
	}

	// Выполнение миграции
	if err := migrations.Up(es); err != nil {
		log.Fatalf("Migration failed: %s", err)
	}

	log.Println("Migration completed successfully")
}
