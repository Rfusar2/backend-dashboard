package main

import (
    _ "fmt"
    "log"
    "net/http"
)


func main() {
	db := &MyDb{}

	err := db.Init("DASHBOARD.db")
	if err != nil { log.Fatal(err) }
	defer db.Close()

	api := &API{DB: db}


	http.HandleFunc("/viewDB", api.TEST)

	http.HandleFunc("/login", api.SESSION)
	http.HandleFunc("/register", api.SESSION)
	http.HandleFunc("/logout", api.SESSION)
	
	http.HandleFunc("/data/pw", api.AuthMiddleware(api.DATA_PW))
	http.HandleFunc("/data/medicalexamination", api.AuthMiddleware(api.DATA_ME))

	log.Println(":8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
