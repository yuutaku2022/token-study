package main

import (
    "database/sql"
    "encoding/json"
    "fmt"
    "log"
    "net/http"
		"time"
)

type User struct {
    Name  string `json:"name"`
    Email string `json:"email"`
		Password string `json:"password"`
}

type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token"`
}

func handleUsers(w http.ResponseWriter, r *http.Request, db *sql.DB) {
		switch r.Method {
		case http.MethodGet:
			fmt.Fprintln(w, "Get users")
			
		
		case http.MethodPost:
			var user User
			err := json.NewDecoder(r.Body).Decode(&user)
			if err != nil {
				http.Error(w, "Invalid JSON", http.StatusBadRequest)
				return
			}

			if user.Name == "" {
				http.Error(w,"Name is required", http.StatusBadRequest)
				return
			}

			if user.Email == "" {
				http.Error(w,"Email is required", http.StatusBadRequest)
				return
			}
			
			if user.Password == "" {
				http.Error(w,"Password is required", http.StatusBadRequest)
				return
			}
			
			passwordHash, err := hashPassword(user.Password)
			if err != nil {
				log.Println(err)
				http.Error(w, "Internal server error", http.StatusInternalServerError)
				return
			}

			_, err = db.Exec(
				"INSERT INTO users (name, email, password_hash) VALUES ($1, $2, $3)",
				user.Name,
				user.Email,
				passwordHash,
			)
			
			if err != nil {
				log.Println(err)
				http.Error(w, "Internal server error", http.StatusInternalServerError)
				return
			}
			
			fmt.Println("Name:", user.Name)
			fmt.Println("Email:", user.Email)

			w.Header().Set("Content-Type", "application/json")

			response := map[string]string{
				"message": "User registered",
				"name": user.Name,
				"email": user.Email,
			}

			json.NewEncoder(w).Encode(response)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
}

func handleLogin(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	switch r.Method {
	case http.MethodPost:
		var user User
		var userID int
		var hashedPassword string
		
		err := json.NewDecoder(r.Body).Decode(&user)
		if err != nil {
			http.Error(w, "Invalid Json", http.StatusBadRequest)
			return
		}

		if user.Email == "" {
			http.Error(w, "Email is required", http.StatusBadRequest)
			return
		}

		if user.Password == "" {
			http.Error(w, "Password is required", http.StatusBadRequest)
			return
		}

		row := db.QueryRow(
			"SELECT id, password_hash FROM users WHERE email = $1",
			user.Email,
		)
		err = row.Scan(&userID, &hashedPassword)
		if err == sql.ErrNoRows {
			http.Error(w, "Invalid email or password", http.StatusUnauthorized)
			return
		}

		if err != nil {
			log.Println(err)
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}

		if !verifyPassword(user.Password, hashedPassword) {
			http.Error(w, "Invalid email or password", http.StatusUnauthorized)
			return
		}
		
		token, err := generateToken(userID)
		if err != nil {
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}

		refreshToken, err := generateRefreshToken()
		if err != nil {
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}

		hashedRefreshToken := hashRefreshToken(refreshToken)

		_, err = db.Exec(
			"INSERT INTO refresh_tokens (user_id, token_hash, expires_at) VALUES($1, $2, $3)",
			userID,
			hashedRefreshToken,
			time.Now().Add(24 * 7 * time.Hour),
		)

		if err != nil {
				log.Println(err)
				http.Error(w, "Internal server error", http.StatusInternalServerError)
				return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		response := map[string]string{
			"message": "Login successful",
			"token": token,
			"refresh_token": refreshToken,
		}


		json.NewEncoder(w).Encode(response)
	}
}

func handleProfile(w http.ResponseWriter, r *http.Request, db *sql.DB){
	if r.Method != http.MethodGet {
    http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
    return
	}
  var userName string
	var userEmail string

	userID, ok := r.Context().Value(userIDKey).(int)
  if !ok {
    http.Error(w, "Internal Server Error", http.StatusInternalServerError)
    return
  }

	fmt.Println(userID)

	row := db.QueryRow(
		"SELECT name, email FROM users WHERE id = $1",
		userID,
	)
	err := row.Scan(&userName, &userEmail)
	if err != nil {
			if err == sql.ErrNoRows {
					http.Error(w, "User not found", http.StatusNotFound)
					return
			}

			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
	}

	profile := map[string]interface{}{
		"id": userID,
		"name": userName,
		"email": userEmail,
	}
	fmt.Println(profile)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(profile)

}

func handleRefreshToken(w http.ResponseWriter, r *http.Request, db *sql.DB){
	if r.Method != http.MethodPost {
    http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
    return		
	}
	
	var req RefreshTokenRequest
	var userID int
	var expiresAt time.Time

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return		
	}

	if req.RefreshToken == "" {
		http.Error(w,"Bad RefreshToken", http.StatusBadRequest)
		return		
	}

	hashedRefreshToken := hashRefreshToken(req.RefreshToken)

	row := db.QueryRow(
		"SELECT user_id,expires_at FROM refresh_tokens WHERE token_hash=$1",
		hashedRefreshToken,
	)
	err = row.Scan(&userID, &expiresAt)
	if err == sql.ErrNoRows {
		http.Error(w, "Invalid RefreshToken", http.StatusUnauthorized)
		return
	}

	if err != nil {
		log.Println(err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	if expiresAt.Before(time.Now()) {
		http.Error(w, "expired RefreshToken", http.StatusUnauthorized)
		return
	}

	// トランザクション処理開始
	tx, err := db.Begin()
	if err != nil {
		log.Println(err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	// 古いリフレッシュトークンを削除
	_, err = tx.Exec(
		"DELETE FROM refresh_tokens WHERE token_hash=$1",
		hashedRefreshToken,
	)

	if err != nil {
		log.Println(err)
		tx.Rollback()
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	// 新しいリフレッシュトークンを生成
	newRefreshToken, err := generateRefreshToken()
	
	if err != nil {
		tx.Rollback()
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	newHashToken := hashRefreshToken(newRefreshToken)

	// リフレッシュトークンを保存
	_, err = tx.Exec(
		"INSERT INTO refresh_tokens (user_id, token_hash, expires_at) VALUES ($1, $2, $3)",
		userID,
		newHashToken,
		time.Now().Add(7 * 24 * time.Hour),
	)

	if err != nil {
		tx.Rollback()
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	newToken, err := generateToken(userID)
	if err != nil {
		tx.Rollback()
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	err = tx.Commit()
	if err != nil {
		log.Println(err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	response := map[string]string{
		"message": "Refresh successful",
		"token": newToken,
		"refresh_token": newRefreshToken,
	}

	json.NewEncoder(w).Encode(response)
}

func handleLogout(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	// var req RefreshTokenRequest

	// err := json.NewDecoder(r.Body).Decode(&req)
	// if err != nil {
	// 	http.Error(w, "Invalid JSON", http.StatusBadRequest)
	// 	return
	// }

	// if req.RefreshToken == "" {
	// 	http.Error(w, "Bad RefreshToken", http.StatusBadRequest)
	// 	return
	// }

	// hashedRefreshToken := hashRefreshToken(req.RefreshToken)

	userID, ok := r.Context().Value(userIDKey).(int)
	if !ok {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}

	_, err := db.Exec(
		"DELETE FROM refresh_tokens WHERE user_id=$1",
		userID,
	)

	if err != nil {
		log.Println(err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	response := map[string]string{
		"message": "Logout successful",
	}

	json.NewEncoder(w).Encode(response)
}
