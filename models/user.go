package models

import (
	"errors"
	"strings"

	"github.com/aungkokoye/go_restapi/db"
	"github.com/aungkokoye/go_restapi/utils"
)

type User struct {
	ID int64	 	`json:"id"`
	Email string 	`json:"email" binding:"required,email"`
	Password string	`json:"password" binding:"required"`
}

func GetAllUsers() ([]User, error) {
	var users []User
	query := "SELECT * FROM users"
	rows, err := db.DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var user User
		err := rows.Scan(&user.ID, &user.Email, &user.Password)
		if err != nil {
			return nil, err
		}

		user.Password = "***"

		users = append(users, user)
	}

	return users, nil
}


func (u *User) Save() error {
	query := `INSERT INTO users(email, password)
		VALUES(?, ?)`
	stmt, err := db.DB.Prepare(query)

	if err != nil {
		return err
	}

	defer stmt.Close()

	hash, err := utils.GenerateHashPassword(u.Password)
	if err != nil {
		return err
	}
	result, err := stmt.Exec(u.Email, hash)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint failed") {
			return errors.New("email already exists")
		}
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	u.ID = id

	return nil
}

func (u *User) CheckPassword() error {
	query := "SELECT id, password FROM users WHERE email=?"
	row := db.DB.QueryRow(query, u.Email)

	var hash string
	err := row.Scan(&u.ID, &hash)
	if err != nil {
		return errors.New("invalid credentials")
	}

	if !utils.CheckPassword(u.Password, hash) {
		return errors.New("invalid credentials")
	}

	return nil
}
