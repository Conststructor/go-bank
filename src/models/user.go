package models

type User struct {
	Id           int
	Name         string
	PasswordHash string
	Email        string
}
