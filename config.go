package main

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
)

const Q_createDatabase = `
CREATE TABLE IF NOT EXISTS passwords (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
	idUser TEXT NOT NULL,
    site TEXT NOT NULL,
    value TEXT NOT NULL,
    lastUpdate TEXT NOT NULL,
    link TEXT
);
CREATE TABLE IF NOT EXISTS medicalExamination (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    date TEXT NOT NULL,
    hours TEXT NOT NULL,
    location TEXT NOT NULL,
    type TEXT NOT NULL,
    status TEXT NOT NULL,
    amount TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS session (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
	idUser TEXT NOT NULL,
    value TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS users (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    password TEXT NOT NULL,
	role TEXT NOT NULL
);`

//USERS/Session DB
const Q_checkSession = `
	SELECT value FROM session WHERE value = (?)
`
const Q_createSession = `
	INSERT INTO session (idUser, value) VALUES (?,?)
`
const Q_deleteSession = `
	DELETE FROM session WHERE idUser = ?
`
const Q_getPassword = `
	SELECT password, id FROM users WHERE name = ?
`
const Q_createUser = `
	INSERT INTO users (name, password, role) 
	SELECT ?,?,?
	WHERE NOT EXISTS (
		SELECT 1 FROM users WHERE name = ?
	)
`

//Password DB
const Q_insertPassword = `
	INSERT INTO passwords (idUser, site, value, lastUpdate) VALUES (?,?,?,?)
`
const Q_getPasswords = `
	SELECT * FROM passwords WHERE idUser = ?
`


func Encrypt(plaintext string) (string, error) {
	block, err := aes.NewCipher(SecretKey)
	if err != nil { return "", err }
	gcm, err := cipher.NewGCM(block)
	if err != nil { return "", err }
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil { return "", err }
	ciphertext := gcm.Seal(nonce, nonce, []byte(plaintext), nil)
	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

// Decrypt decrypts a ciphertext string.
func Decrypt(encrypted string) (string, error) {
	data, err := base64.StdEncoding.DecodeString(encrypted)
	if err != nil { return "", err }
	block, err := aes.NewCipher(SecretKey)
	if err != nil { return "", err }
	gcm, err := cipher.NewGCM(block)
	if err != nil { return "", err }
	nonceSize := gcm.NonceSize()
	if len(data) < nonceSize {
		return "", errors.New("invalid ciphertext")
	}
	nonce, ciphertext := data[:nonceSize], data[nonceSize:]
	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil { return "", err }
	return string(plaintext), nil
}

func GenerateSessionID() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil { return "", err }
	return hex.EncodeToString(b), nil
}

func HashSessionID(id string) string {
	hash := sha256.Sum256([]byte(id))
	return hex.EncodeToString(hash[:])
}
