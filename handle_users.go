package main

import (
	"log"
	"net/http"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/niki-durak/chirpy/internal/database"
	"github.com/niki-durak/chirpy/internal/auth"
)

func (apiCfg apiConfig) handleCreateUser(w http.ResponseWriter, r *http.Request) {
	type userRequest struct {
		Email string `json:"email"`
		Password string `json:"password"`
	}
	decoder := json.NewDecoder(r.Body)
	uReq := userRequest{}
	err := decoder.Decode(&uReq)
	if err != nil{
		log.Println(err)
		w.WriteHeader(500)
		return
	}
	now := time.Now()
	hash, err := auth.HashPassword(uReq.Password)
	if err != nil{
		log.Println(err)
		w.WriteHeader(500)
		return
	}
	userParams := database.CreateUserParams{
		ID: uuid.New(),
		CreatedAt: now,
		UpdatedAt: now,
		Email: uReq.Email,
		HashedPassword: hash,
	}
	user, err := apiCfg.db.CreateUser(r.Context(), userParams)
	if err != nil{
		log.Println(err)
		w.WriteHeader(500)
		return
	}
	type userResponse struct {
		ID        uuid.UUID `json:"id"`
		CreatedAt time.Time `json:"created_at"`
		UpdatedAt time.Time `json:"updated_at"`
		Email     string    `json:"email"`
		IsChirpyRed bool    `json:"is_chirpy_red"`
	}
	var uRes userResponse
	uRes.ID = user.ID
	uRes.CreatedAt = user.CreatedAt
	uRes.UpdatedAt = user.UpdatedAt
	uRes.Email = user.Email



	data, err := json.Marshal(&uRes)
	if err != nil {
		log.Println(err)
		w.WriteHeader(500)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(201)
	w.Write(data)
}

func (apiCfg apiConfig) handleReset(w http.ResponseWriter, r *http.Request) {
	if apiCfg.platform == "dev"{
		err := apiCfg.db.DeleteAllUsers(r.Context())
		if err != nil{
			log.Println(err)
			w.WriteHeader(500)
			return
		}
	} else { 
		w.WriteHeader(403)
	}
}

func (apiCfg apiConfig) handleLogin(w http.ResponseWriter, r *http.Request) {
	type userRequest struct {
		Email string `json:"email"`
		Password string `json:"password"`
	}
	decoder := json.NewDecoder(r.Body)
	uReq := userRequest{}
	err := decoder.Decode(&uReq)
	if err != nil{
		log.Println(err)
		w.WriteHeader(500)
		return
	}
	user, err := apiCfg.db.GetUserByEmail(r.Context(), uReq.Email)
	if err != nil{
		log.Println("Incorrect email or password")
		w.WriteHeader(401)
		return
	}
	
	check, err := auth.CheckPasswordHash(uReq.Password, user.HashedPassword)
	if err != nil{
		log.Println("inocorrect email or password")
		w.WriteHeader(401)
		return
	}
	if check{
		type userResponse struct {
		ID        uuid.UUID `json:"id"`
		CreatedAt time.Time `json:"created_at"`
		UpdatedAt time.Time `json:"updated_at"`
		Email     string    `json:"email"`
		Token     string    `json:"token"`
		RefreshToken string `json:"refresh_token"`
		IsChirpyRed bool    `json:"is_chirpy_red"`
	}
		expiresIn := time.Hour
		token, err := auth.MakeJWT(user.ID, apiCfg.secret, expiresIn)
		if err != nil{
			log.Println("token error")
			w.WriteHeader(500)
			return
		}
		refreshToken := auth.MakeRefreshToken()
		refreshTokenParams := database.CreateRefreshTokenParams{
			Token: refreshToken,
			UserID: user.ID,
			ExpiresAt: time.Now().Add(60*24*time.Hour), 
		}
		_, err = apiCfg.db.CreateRefreshToken(r.Context(), refreshTokenParams)
		if err != nil{
			log.Println("refresh token error")
			w.WriteHeader(500)
			return
		}
		var uRes userResponse
		uRes.ID = user.ID
		uRes.CreatedAt = user.CreatedAt
		uRes.UpdatedAt = user.UpdatedAt
		uRes.Email = user.Email
		uRes.Token = token
		uRes.RefreshToken = refreshToken
		uRes.IsChirpyRed = true



		data, err := json.Marshal(&uRes)
		if err != nil {
			log.Println(err)
			w.WriteHeader(500)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(200)
		w.Write(data)
	} else {
		log.Println("Incorrect email or password")
		w.WriteHeader(401)
		return
	}
}
