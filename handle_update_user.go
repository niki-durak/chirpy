package main

import (
	"log"
	"time"
	"github.com/google/uuid"
	"net/http"
	"github.com/niki-durak/chirpy/internal/auth"
	"github.com/niki-durak/chirpy/internal/database"
	"encoding/json"
)

func (apiCfg apiConfig) handleUpdateUser(w http.ResponseWriter, r *http.Request){
	token, err := auth.GetBearerToken(r.Header)
	if err != nil{
		w.WriteHeader(401)
		return
	}
	userID, err := auth.ValidateJWT(token, apiCfg.secret)
	if err != nil{
		w.WriteHeader(401)
		return
	}
	type Request struct{
		Email string `json:"email"`
		Password string `json:"password"`
	}
	decoder := json.NewDecoder(r.Body)
	req := Request{}
	err = decoder.Decode(&req)
	if err != nil{
		log.Println(err)
		w.WriteHeader(500)
		return
	}
	hash, err := auth.HashPassword(req.Password)
	if err != nil{
		log.Println(err)
		w.WriteHeader(500)
		return
	}
	user, err := apiCfg.db.UpdateUser(r.Context(), database.UpdateUserParams{
		ID: userID,
		Email: req.Email,
		HashedPassword: hash,
})
	if err != nil{
		w.WriteHeader(500)
		return
	}
	type Response struct{
		ID        uuid.UUID `json:"id"`
		CreatedAt time.Time `json:"created_at"`
		UpdatedAt time.Time `json:"updated_at"`
		Email     string    `json:"email"`
		IsChirpyRed bool    `json:"is_chirpy_red"`
	}
	res := Response{
		ID: user.ID,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
		Email: user.Email,
	}
	
	data, err := json.Marshal(&res)
	if err != nil{
		w.WriteHeader(500)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(200)
	w.Write(data)
}