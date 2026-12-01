package main

import (
    "fmt"
    _ "log"
    "net/http"
	_ "time"
	"encoding/json"
	"golang.org/x/crypto/bcrypt"
	_ "database/sql"
)

type API struct {
	DB *MyDb
}


func (a *API) AuthMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("session")
		if err != nil {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		var value string
		err = a.DB.db.QueryRow(`
			SELECT value FROM session WHERE value = ?
		`, cookie.Value).Scan(&value)

		if err != nil {
		    http.Error(w, "Database error", http.StatusInternalServerError)
		    return
		}		
		next.ServeHTTP(w, r)
	}
}

func (a *API) TEST(w http.ResponseWriter, r *http.Request) {
	nameTables := []string{
		"users",
		"passwords",
		"medicalExamination",
		"session",
	}

	dbs := make(map[string][][]string)

	for _, table := range nameTables {
		result, err := QueryTable(a.DB.db, table)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		dbs[table] = result
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(dbs)
}


func (a *API) SESSION(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	switch r.URL.Path {
	
	case "/register":
		var body BodyRegisterUser
		if err:= json.NewDecoder(r.Body).Decode(&body); err!=nil{
			http.Error(w, "JSON isinvalid", 401)
		}
		password, err := bcrypt.GenerateFromPassword([]byte(body.Password), 12)
		_, err = a.DB.db.Exec(`
			INSERT INTO users (name, password, rule) VALUES (?,?,?)
		`, body.Name, string(password), body.Rule)
		
		if err!=nil {
			http.Error(w, "User not registered", 404)
		
		} 
		w.Write([]byte("User registered"))
	
	case "/login" :
		var body BodyLoginUser
		if err:= json.NewDecoder(r.Body).Decode(&body); err!=nil{
			http.Error(w, "JSON isinvalid", 401)
		}
		var passwordHash string

		err := a.DB.db.QueryRow(`
			SELECT password FROM users WHERE name = ?
		`, body.Name).Scan(&passwordHash)

		if err!=nil{
			http.Error(w, "User not found", 404)
			return
		}

		if bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(body.Password)) != nil {
			http.Error(w, "Password is not correct", 415)
			return
		}

		if a.createSession(w) != nil {
			http.Error(w, "Error to create session", 415)
			return
		}
		w.Write([]byte("User logged"))

	case "/logout" :
		w.Write([]byte("OK"))

	default:
		fmt.Println(r.URL.Path)
		http.Error(w, "Page not found", 404)
	}

}

func (a *API) DATA_PW(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		// Recupera password

	case http.MethodPut:
		// Aggiorna password

	case http.MethodPatch:
		// Modifica password

	case http.MethodDelete:
		// Elimina password

	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func (a *API) DATA_ME(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		// Recupera informazioni utente

	case http.MethodPut:
		// Aggiorna informazioni utente

	case http.MethodPatch:
		// Modifica informazioni utente

	case http.MethodDelete:
		// Elimina utente

	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func (a *API) DATA_SESSION(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		// GET SESSION
	case http.MethodDelete:
		// Elimina sessione

	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}
func (a *API) createSession(w http.ResponseWriter) error {
	sessionID, err := GenerateSessionID()
	if err != nil { return err }

	hash := HashSessionID(sessionID)

	_, err = a.DB.db.Exec("INSERT INTO session (value) VALUES (?)", hash)

	if err != nil { return err }

	http.SetCookie(w, &http.Cookie{
		Name:     "sessionDashboard",
		Value:    hash,
		Path:     "/",
		HttpOnly: false,
		//Secure:   true,
		SameSite: http.SameSiteLaxMode,
		//Expires:  expires,
		//MaxAge:   3600,
	})

	return nil
}
