package main

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"log"
	"net/http"

	_ "modernc.org/sqlite"
)

var db *sql.DB
var sessions = map[string]string{}

type Account struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func main() {
	var err error
	db, err = sql.Open("sqlite", "../Database/data.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	createTable := "CREATE TABLE IF NOT EXISTS Account (id INTEGER PRIMARY KEY AUTOINCREMENT, Username TEXT UNIQUE NOT NULL, Password TEXT NOT NULL)"

	db.Exec(createTable)

	http.HandleFunc("/register", handleRegister)
	http.HandleFunc("/login", handleLogin)
	http.HandleFunc("/logout", handleLogout)
	http.HandleFunc("/check-session", handleSession)

	http.Handle("/", http.FileServer(http.Dir("../WebAuth")))

	log.Println("Server sedang berjalan di http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func enableCORS(w http.ResponseWriter, r *http.Request) {
	//tamnbah ini dari sini (
	origin := r.Header.Get("Origin")
	if origin != "" {
		w.Header().Set("Access-Control-Allow-Origin", origin)
	} else {
		w.Header().Set("Access-Control-Allow-Origin", "*")
	}
	// )sampai sini
	w.Header().Set("Access-Control-Allow-Credentials", "true")
	w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Security-Policy", "default-src 'self'")
}

func generateToken() string {
	var b = make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func handleLogin(w http.ResponseWriter, r *http.Request) {
	enableCORS(w, r)
	if r.Method == http.MethodOptions {
		return
	}

	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	var input Account
	err := json.NewDecoder(r.Body).Decode(&input)
	if err != nil {
		http.Error(w, "Invalid Request Body", http.StatusBadRequest)
		return
	}

	var StroredPassword string
	err = db.QueryRow("SELECT Password FROM Account WHERE Username = ?", input.Username).Scan(&StroredPassword)
	if err != nil {
		http.Error(w, "Username Not Registered", http.StatusUnauthorized)
		return
	}

	if input.Password != StroredPassword {
		http.Error(w, "Password is Wrong", http.StatusUnauthorized)
		return
	}

	token := generateToken()
	sessions[token] = input.Username

	http.SetCookie(w, &http.Cookie{
		Name:     "session_token",
		Value:    token,
		Path:     "/",
		HttpOnly: true,
	})

	w.WriteHeader(http.StatusAccepted)
	w.Write([]byte("Login Success"))
}

func handleRegister(w http.ResponseWriter, r *http.Request) {
	enableCORS(w, r)
	if r.Method == http.MethodOptions {
		return
	}

	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	var a Account
	err := json.NewDecoder(r.Body).Decode(&a)
	if err != nil {
		http.Error(w, "Invalid Request Body", http.StatusBadRequest)
		return
	}

	_, err = db.Exec("INSERT INTO Account (Username, Password) VALUES (?,?)", a.Username, a.Password)
	if err != nil {
		http.Error(w, "Username are used", http.StatusConflict)
		return
	}

	w.WriteHeader(http.StatusCreated)
	w.Write([]byte("Register Success"))
}

func handleLogout(w http.ResponseWriter, r *http.Request) {
	enableCORS(w, r)

	if r.Method == http.MethodOptions {
		return
	}

	cookie, err := r.Cookie("session_token")
	if err != nil {
		http.Error(w, "You are not logged in", http.StatusUnauthorized)
		return
	}

	delete(sessions, cookie.Value)

	http.SetCookie(w, &http.Cookie{
		Name:     "session_token",
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
	})

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Logout Success"))
}

func handleSession(w http.ResponseWriter, r *http.Request) {
	enableCORS(w, r)

	if r.Method == http.MethodOptions {
		return
	}

	cookie, err := r.Cookie("session_token")
	if err != nil {
		http.Error(w, "You are not logged in", http.StatusUnauthorized)
		return
	}

	username, exists := sessions[cookie.Value]
	if !exists {
		http.Error(w, "Your session is not validated", http.StatusUnauthorized)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Your session is valid for" + username))
}
