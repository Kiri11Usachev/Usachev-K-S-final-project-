package api

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var appPassword string

type SignInRequest struct {
	Password string `json:"password"`
}

type SignInResponse struct {
	Token string `json:"token,omitempty"`
	Error string `json:"error,omitempty"`
}

func SetPassword(password string) {
	appPassword = password
}

func signinHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErrorStatus(w, http.StatusMethodNotAllowed, fmt.Errorf("method not allowed"))
		return
	}

	if appPassword == "" {
		writeError(w, fmt.Errorf("пароль не задан"))
		return
	}

	var req SignInRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErrorStatus(w, http.StatusBadRequest, err)
		return
	}

	if req.Password != appPassword {
		writeJson(w, SignInResponse{
			Error: "Неверный пароль",
		})
		return
	}

	token, err := makeToken(appPassword)
	if err != nil {
		writeErrorStatus(w, http.StatusInternalServerError, err)
		return
	}

	writeJson(w, SignInResponse{
		Token: token,
	})
}

func auth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if appPassword == "" {
			next(w, r)
			return
		}

		cookie, err := r.Cookie("token")
		if err != nil || cookie.Value == "" {
			http.Error(w, "Authentication required", http.StatusUnauthorized)
			return
		}

		if !validToken(cookie.Value, appPassword) {
			http.Error(w, "Authentication required", http.StatusUnauthorized)
			return
		}

		next(w, r)
	}
}

func makeToken(password string) (string, error) {
	hash := passwordHash(password)

	claims := jwt.MapClaims{
		"hash": hash,
		"exp":  time.Now().Add(8 * time.Hour).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	return token.SignedString([]byte(hash))
}

func validToken(tokenString string, password string) bool {
	hash := passwordHash(password)

	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method")
		}

		return []byte(hash), nil
	})

	if err != nil || !token.Valid {
		return false
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return false
	}

	tokenHash, ok := claims["hash"].(string)
	if !ok {
		return false
	}

	return tokenHash == hash
}

func passwordHash(password string) string {
	sum := sha256.Sum256([]byte(password))
	return hex.EncodeToString(sum[:])
}
