package main

import (
	"database/sql"
)

type BodyRegisterUser struct {
	Name     string `json:name`
	Password string `json:password`
	Role     string `json:role`
}

type BodyLoginUser struct {
	Name     string `json:name`
	Password string `json:password`
}

// PWS
type BodyViewPasswords struct {
	IdUser string `json:idUser`
}
type BodyRegisterPassword struct {
	Id         string         `json:id`
	IdUser     string         `json:idUser`
	Site       string         `json:site`
	Value      string         `json:value`
	LastUpdate string         `json:lastUpdate`
	Link       sql.NullString `json:link,omitempty`
}

type BodyDeleteRecord struct {
	Id string `json:id`
}
