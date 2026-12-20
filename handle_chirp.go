package main

import (
	"log"
	"net/http"
	"encoding/json"
	"time"
	"errors"
	"sort"
	
	"database/sql"
	"github.com/google/uuid"
	"github.com/niki-durak/chirpy/internal/database"
	"github.com/niki-durak/chirpy/internal/auth"
)

func (apiCfg apiConfig) handleCreateChirp(w http.ResponseWriter, r *http.Request){
	type chirpRequest struct {
		Body string `json:"body"`
		UserID uuid.UUID `json:"user_id"`
	}
	var chirpReq chirpRequest
	decoder := json.NewDecoder(r.Body)
	err := decoder.Decode(&chirpReq)
	if err != nil{
		log.Println(err)
		w.WriteHeader(500)
		return
	}
	if len(chirpReq.Body) <= 140 {
		chirpReq.Body = replaceBadWords(chirpReq.Body)
		now := time.Now()
		
		token, err := auth.GetBearerToken(r.Header)
		if err != nil{
			log.Println(err)
			w.WriteHeader(401)
			return
		}
		id, err := auth.ValidateJWT(token, apiCfg.secret)
		if err != nil{
			log.Println(err)
			w.WriteHeader(401)
			return
		}
		chirpParams := database.CreateChirpParams{
			ID: uuid.New(),
			CreatedAt: now,
			UpdatedAt: now,
			Body:	   chirpReq.Body,
			UserID:   id,
		}
		chirp, err := apiCfg.db.CreateChirp(r.Context(), chirpParams)
		if err != nil{
			log.Println(err)
			w.WriteHeader(500)
			return
		}
		type chirpResponse struct {
			ID        uuid.UUID `json:"id"`
			CreatedAt time.Time `json:"created_at"`
			UpdatedAt time.Time `json:"updated_at"`
			Body     string    `json:"body"`
			UserID   uuid.UUID  `json:"user_id"`
		}
		var cRes chirpResponse
		cRes.ID = chirp.ID
		cRes.CreatedAt = chirp.CreatedAt
		cRes.UpdatedAt = chirp.UpdatedAt
		cRes.Body = chirp.Body
		cRes.UserID = chirp.UserID
		
		data, err := json.Marshal(cRes)
		if err != nil {
			log.Println(err)
			w.WriteHeader(500)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(201)
		w.Write(data)
	} else {
		type errorResponse struct {
			Error string `json:"error"`
		}
		errResp := errorResponse{
			Error: "Chirp is too long",
		}
		data, err := json.Marshal(errResp)
		if err != nil {
			log.Println(err)
			w.WriteHeader(500)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(400)
		w.Write(data)
	}
	
}

func (apiCfg apiConfig) handleGetChirps(w http.ResponseWriter, r *http.Request){
	authorIDString := r.URL.Query().Get("author_id")
	var chirps []database.Chirp
	var err error
	if authorIDString != ""{
		authorID, err := uuid.Parse(authorIDString)
		if err != nil{
			w.WriteHeader(400)
			return
		}
		chirps, err = apiCfg.db.GetChirpsByAuthor(r.Context(), authorID)
	} else {
		chirps, err = apiCfg.db.GetChirps(r.Context())
	}
	if err != nil{
		log.Println(err)
		w.WriteHeader(500)
		return
	}
	order := r.URL.Query().Get("sort")
	sort.Slice(chirps, func(i, j int) bool {
		if order == "desc" {
			return chirps[i].CreatedAt.After(chirps[j].CreatedAt) 
		} 
		return chirps[i].CreatedAt.Before(chirps[j].CreatedAt)
	})
	type chirpResponse struct {
		ID        uuid.UUID `json:"id"`
		CreatedAt time.Time `json:"created_at"`
		UpdatedAt time.Time `json:"updated_at"`
		Body     string    `json:"body"`
		UserID   uuid.UUID  `json:"user_id"`
	}
	chirpsResponse := []chirpResponse{}
	for _, chirp := range chirps {
		chirpsResponse = append(chirpsResponse, chirpResponse{
			ID:        chirp.ID,
			CreatedAt: chirp.CreatedAt,
			UpdatedAt: chirp.UpdatedAt,
			Body:      chirp.Body,
			UserID:    chirp.UserID,
		})
	}
	data, err := json.Marshal(chirpsResponse)
	if err != nil {
		log.Println(err)
		w.WriteHeader(500)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(200)
	w.Write(data)
}

func (apiCfg apiConfig) handleGetChirp(w http.ResponseWriter, r *http.Request){
	chirpIDString := r.PathValue("chirpID")
	chirpID, err := uuid.Parse(chirpIDString)
	if err != nil{
		log.Println(err)
		w.WriteHeader(404)
		return
	}
	chirp, err := apiCfg.db.GetChirp(r.Context(), chirpID)
	if err != nil{
		log.Println(err)
		w.WriteHeader(404)
		return
	}
	type chirpResponse struct {
		ID        uuid.UUID `json:"id"`
		CreatedAt time.Time `json:"created_at"`
		UpdatedAt time.Time `json:"updated_at"`
		Body     string    `json:"body"`
		UserID   uuid.UUID  `json:"user_id"`
	}
	cResp := chirpResponse{
		ID: chirp.ID,
		CreatedAt: chirp.CreatedAt,
		UpdatedAt: chirp.UpdatedAt,
		Body: chirp.Body,
		UserID: chirp.UserID,
	}
	data, err := json.Marshal(cResp)
	if err != nil {
		log.Println(err)
		w.WriteHeader(500)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(200)
	w.Write(data)
}

func (apiCfg apiConfig) handleDeleteChirp(w http.ResponseWriter, r *http.Request){
	chirpIDString := r.PathValue("chirpID")
	chirpID, err := uuid.Parse(chirpIDString)
	if err != nil{
		log.Println(err)
		w.WriteHeader(404)
		return
	}
	chirp, err := apiCfg.db.GetChirp(r.Context(), chirpID)
	if err != nil{
		log.Println(err)
		w.WriteHeader(404)
		return
	}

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

	if chirp.UserID != userID{
		w.WriteHeader(403)
		return
	}

	err = apiCfg.db.DeleteChirp(r.Context(), chirpID)
	if err != nil{
		w.WriteHeader(404)
		return
	}
	w.WriteHeader(204)
}

func (apiCfg apiConfig) handleChirpyRed(w http.ResponseWriter, r *http.Request){
	apiKey, err := auth.GetAPIKey(r.Header)
	if err != nil{
		w.WriteHeader(401)
		return
	}
	if apiKey != apiCfg.polka{
		log.Println("wrong apikey")
		w.WriteHeader(401)
		return
	}
	type Request struct{
		Event string `json:"event"`
		Data struct{
			UserID uuid.UUID `json:"user_id"`
		} `json:"data"`
	}
	decoder := json.NewDecoder(r.Body)
	req := Request{}
	err = decoder.Decode(&req)
	if err != nil{
		log.Println(err)
		w.WriteHeader(500)
		return
	}
	if req.Event != "user.upgraded"{
		w.WriteHeader(204)
		return
	}
	_, err = apiCfg.db.UpdateIsChirpyRed(r.Context(), req.Data.UserID)
	if err != nil{
		if errors.Is(err, sql.ErrNoRows){
			w.WriteHeader(404)
			return
		}
		w.WriteHeader(500)
		return
	}
	w.WriteHeader(204)
}