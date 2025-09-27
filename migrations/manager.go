package migrations

import (
	"log"

	elasticsearch "github.com/elastic/go-elasticsearch/v9"
)

// Migration описывает миграцию.
type Migration struct {
	ID   string
	Up   func(es *elasticsearch.Client) error
	Down func(es *elasticsearch.Client) error
}

var migrations []Migration

// Register добавляет миграцию в список.
func Register(m Migration) {
	migrations = append(migrations, m)
}

// Up запускает все миграции по порядку.
func Up(es *elasticsearch.Client) error {
	for _, m := range migrations {
		log.Printf("Running migration: %s", m.ID)
		if err := m.Up(es); err != nil {
			return err
		}
	}
	return nil
}

// Down откатывает все миграции в обратном порядке.
func Down(es *elasticsearch.Client) error {
	for i := len(migrations) - 1; i >= 0; i-- {
		m := migrations[i]
		log.Printf("Reverting migration: %s", m.ID)
		if err := m.Down(es); err != nil {
			return err
		}
	}
	return nil
}
