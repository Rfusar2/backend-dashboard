package main

import (
    "fmt"
	"log"
    "net/http"
	_ "time"
	"encoding/json"
	"golang.org/x/crypto/bcrypt"
	_ "database/sql"
)


func (a *API) AuthMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		cookie, err := r.Cookie(NameCookieSession)
		if err != nil { http.Error(w, err.Error(), 415);return }

		var value string
		err = a.DB.QueryRow(Q_checkSession, cookie.Value).Scan(&value)

		if err != nil { http.Error(w, "Database error", 500);return }	
		next.ServeHTTP(w, r)
	}
}

func (a *API) SESSION(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed);return
	}
	log.Println(r.URL.Path)

	switch r.URL.Path {
	
	case "/register":
		var body BodyRegisterUser
		if err:= json.NewDecoder(r.Body).Decode(&body); err!=nil{
			http.Error(w, "JSON isinvalid", 401); return
		}
		password, err := bcrypt.GenerateFromPassword([]byte(body.Password), 12)
		_, err = a.DB.Exec(Q_createUser, body.Name, string(password), body.Role, body.Name)
		
		if err!=nil { http.Error(w, err.Error(), 415);return }
		w.Write([]byte("User registered"))
	
	case "/login" :
		var body BodyLoginUser
		if err:= json.NewDecoder(r.Body).Decode(&body); err!=nil{
			http.Error(w, "JSON isinvalid", 401)
		}
		var passwordHash string
		var idUser string

		err := a.DB.QueryRow(Q_getPassword, body.Name).Scan(&passwordHash, &idUser)

		if err!=nil{ http.Error(w, "User not found", 404);return }

		if bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(body.Password)) != nil {
			http.Error(w, "Password is not correct", 415);return 
		}

		_, err = a.DB.Exec(Q_deleteSession, idUser)
		if err!=nil{http.Error(w, "Error to delete session user", 500);return }

		if err = a.createSession(w, idUser); err !=nil {
			http.Error(w, err.Error(), 415);return
		}

		jsonData, err := json.Marshal(map[string]string{"idUser": idUser})
		w.Header().Set("Content-Type", "application/json")
		w.Write(jsonData)

	case "/logout" :
		var body BodyRecord
		if err := json.NewDecoder(r.Body).Decode(&body); err!=nil{
			http.Error(w, "JSON isinvalid", 401); return
		}
		_, err := a.DB.Exec(Q_deleteSession, body.Id)
		if err!=nil{http.Error(w, "Error to delete session user", 500);return }

		w.Write([]byte("User logged out"))

	default:
		fmt.Println(r.URL.Path)
		http.Error(w, "Page not found", 404)
	}

}

func (a *API) DATA_PW(w http.ResponseWriter, r *http.Request) {
	switch r.Method {

	case http.MethodPost:
    	var body BodyViewPasswords
    	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, "JSON is invalid", 415);return
    	}

		log.Println(body.IdUser)

    	rows, err := a.DB.Query(Q_getPasswords, body.IdUser)
    	if err != nil { http.Error(w, err.Error(), 500);return }
    	defer rows.Close()

    	var result []BodyRegisterPassword
    	for rows.Next() {
    	    var password BodyRegisterPassword
    	    err := rows.Scan(
    	        &password.Id,
    	        &password.IdUser,
    	        &password.Site,
    	        &password.Value,
    	        &password.LastUpdate,
    	        &password.Link,
    	    )
    	    if err != nil { http.Error(w, err.Error(), 500);return }
			password.Site, err = Decrypt(password.Site)
    	    if err != nil { http.Error(w, err.Error(), 500);return }
			password.Value, err = Decrypt(password.Value)
    	    if err != nil { http.Error(w, err.Error(), 500);return }
    	    result = append(result, password)
    	}

    	if err := rows.Err(); err != nil { http.Error(w, err.Error(), 500); return }

    	w.Header().Set("Content-Type", "application/json")
    	json.NewEncoder(w).Encode(result)

	case http.MethodPut:
		var body BodyRegisterPassword 
		if err:= json.NewDecoder(r.Body).Decode(&body); err!=nil{ http.Error(w, "JSON is invalid", 401);return }
		site, err := Encrypt(body.Site)
		if err != nil { http.Error(w, "Error Encrypting site value", 500);return }
		password, err := Encrypt(body.Value)
		if err != nil { http.Error(w, "Error Encrypting password value", 500);return }

		var link string
		if body.Link != nil {
			link, err = Encrypt(*body.Link)
			if err != nil { http.Error(w, "Error Encrypting link value", 500);return }
		} else { link = "" }

		_, err = a.DB.Exec(
			Q_insertPassword,
			body.IdUser, 
			site,
			password,
			body.LastUpdate,
			link,
		)
		if err != nil {http.Error(w, err.Error(), 415);return }
		w.Write([]byte("password Inserted"))

	case http.MethodPatch:
		var body BodyRegisterPassword 
		if err:= json.NewDecoder(r.Body).Decode(&body); err!=nil{ http.Error(w, "JSON is invalid", 401);return }

		site, err := Encrypt(body.Site)
		if err != nil { http.Error(w, "Error Encrypting site value", 500);return }
		password, err := Encrypt(body.Value)
		if err != nil { http.Error(w, "Error Encrypting password value", 500);return }
		
		var link string
		if body.Link != nil {
			link, err = Encrypt(*body.Link)
			if err != nil { http.Error(w, "Error Encrypting link value", 500);return }
		} else { link = "" }
		
		_, err = a.DB.Exec(
			Q_updatePassword,
			site,
			password,
			body.LastUpdate,
			link,
			*body.Id, 
		)
		if err != nil {http.Error(w, "Bad Body Request", 415);return }
		w.Write([]byte("password Updated"))

	case http.MethodDelete:
		var body BodyRegisterPassword 
		if err:= json.NewDecoder(r.Body).Decode(&body); err!=nil{ http.Error(w, "JSON is invalid", 401);return }
		site, err := Encrypt(body.Site)
		if err != nil { http.Error(w, "Error Encrypting site value", 500);return }
		password, err := Encrypt(body.Value)
		if err != nil { http.Error(w, "Error Encrypting password value", 500);return }
		_, err = a.DB.Exec(
			Q_insertPassword,
			body.Id, 
			site,
			password,
			body.LastUpdate,
		)
		if err != nil {http.Error(w, "Bad Body Request", 415);return }
		w.Write([]byte("password Inserted"))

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

	log.Println(r.URL.Path)

	switch r.Method {
	case http.MethodPost:
		var body BodyRecord
		if err:= json.NewDecoder(r.Body).Decode(&body); err!=nil{
			http.Error(w, "JSON isinvalid", 401)
		}
		//log.Println(body)
		var user UserSession
		err := a.DB.QueryRow(Q_getSession, body.Id).Scan(
			&user.IdUser, 
			&user.Name, 
			&user.Role,
		)
		//log.Println(user)
    	if err != nil { http.Error(w, err.Error(), 415);return }
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(user)

	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func (a *API) createSession(w http.ResponseWriter, idUser string) error {
	sessionID, err := GenerateSessionID()
	if err != nil { return err }
	hash := HashSessionID(sessionID)
	_, err = a.DB.Exec(Q_createSession, idUser, hash)

	if err != nil { return err }

	http.SetCookie(w, &http.Cookie{
		Name:     NameCookieSession,
		Value:    hash,
		Path:     "/",
		HttpOnly: false,
		Secure:   false,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   3600,
	})

	return nil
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
		result, err := QueryTable(a.DB, table)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		dbs[table] = result
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(dbs)
}
