package main

import (
	"log"
	"net/http"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/niki-durak/chirpy/internal/database"
)

func (apiCfg apiConfig) handleCreateUser(w http.ResponseWriter, r *http.Request) {
	type emailReq struct {
		Email string `json:"email"`
	}
	decoder := json.NewDecoder(r.Body)
	email := emailReq{}
	err := decoder.Decode(&email)
	if err != nil{
		log.Println(err)
		w.WriteHeader(500)
		return
	}
	now := time.Now()
	userParams := database.CreateUserParams{
		ID: uuid.New(),
		CreatedAt: now,
		UpdatedAt: now,
		Email: email.Email,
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