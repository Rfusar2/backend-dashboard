package main


type BodyRegisterUser struct {
	Name string `json:name`
	Password string `json:password`
	Rule string `json:rule`
}

type BodyLoginUser struct {
	Name string `json:name`
	Password string `json:password`
}
