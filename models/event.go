package models

import (
	"time"

	"github.com/aungkokoye/go_restapi/db"
)

type Event struct {
	ID int64			`json:"id"`
	Name string 		`json:"name" binding:"required"`
	Description string 	`json:"description" binding:"required"`
	Location string 	`json:"location" binding:"required"`
	DateTime time.Time  `json:"date_time" binding:"required"`
	UserID int64		`json:"user_id"`
}

func (e *Event) Save() error {
	query := `INSERT INTO events(name, description, location, date_time, user_id)
	VALUES(?, ?, ?, ?, ?)`
	stmt, err := db.DB.Prepare(query)
	if err != nil {
		return err
	}

	defer stmt.Close()

	result, err := stmt.Exec(e.Name, e.Description, e.Location, e.DateTime, e.UserID)
	if err != nil {
		return err
	}
	id, err  := result.LastInsertId()
	if err != nil {
		return err
	}
	e.ID = id

	return nil
}

func (e *Event) Update() error {
	query := `UPDATE events SET name=?, description=?, location=?, date_time=?, user_id=? WHERE id=?`
	stmt, err := db.DB.Prepare(query)
	if err != nil {
		return err
	}
	defer stmt.Close()

	_, err = stmt.Exec(e.Name, e.Description, e.Location, e.DateTime, e.UserID, e.ID)

	return err
}

func (e Event) GetEvent(id int64) (Event, error){
	var event Event
	query := "SELECT * FROM events WHERE id=?"
	row := db.DB.QueryRow(query, id)

	err := row.Scan(&event.ID, &event.Name, &event.Description, &event.Location, &event.DateTime, &event.UserID)
	if err != nil {
		return Event{}, err
	}

	return event, nil
}

func GetAllEvents() ([]Event, error) {
	var events []Event
	query := "SELECT * FROM events"
	rows, err := db.DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var event Event
		err := rows.Scan(&event.ID, &event.Name, &event.Description, &event.Location, &event.DateTime, &event.UserID)
		if err != nil {
			return nil, err
		}

		events = append(events, event)
	}

	return events, nil
}

func (e *Event) Delete() error {
	query := "DELETE FROM events WHERE id=?"
	stmt, err := db.DB.Prepare(query)
	if err != nil {
		return err
	}

	defer stmt.Close()

	_, err = stmt.Exec(e.ID)

	return err
}

func (e *Event) RegisterEvent(userID int64) error {
	query := `INSERT INTO registers(user_id, event_id) VALUES(?, ?)`
	stmt, err := db.DB.Prepare(query)
	if err != nil {
		return err
	}

	defer stmt.Close()

	_, err = stmt.Exec(userID, e.ID)

	return err
}

func (e *Event) DeleteRegisterEvent(userID int64) error { 
	query := "DELETE FROM registers WHERE event_id=? AND user_id=?"
	stmt, err := db.DB.Prepare(query)
	if err != nil {
		return err
	}

	defer stmt.Close()

	_, err = stmt.Exec(e.ID, userID)

	return err
}
