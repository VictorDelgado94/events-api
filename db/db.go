package db

import (
	"database/sql"
	"examples/codelive/models"
	"fmt"
)

type Store struct {
	db *sql.DB
}

var inserQuery = `insert into events(id, title, description, start_time, end_time)
Values ($1, $2, $3, $4, $5)`

func (s Store) CreateEvent(e models.EventCreatePayload) error {
	_, err := s.db.Exec(inserQuery, e.ID, e.Title, e.Description, e.StartTime, e.EndTime)
	if err != nil {
		return fmt.Errorf("error when storing event in db: %w", err)
	}

	return nil
}
