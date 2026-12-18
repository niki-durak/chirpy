package main

import (
	"log"
	"net/http"
	"encoding/json"
	"time"
	"github.com/niki-durak/chirpy/internal/auth"
)

func (apiCfg apiConfig) handleRefresh(w http.ResponseWriter, r *http.Request){
	token, err := auth.GetBearerToken(r.Header)
	if err != nil{
		w.WriteHeader(401)
		return
	}
	userID, err := apiCfg.db.GetUserFromRefreshToken(r.Context(), token)
	if err != nil{
		w.WriteHeader(401)
		return
	}
	accessToken, err := auth.MakeJWT(userID, apiCfg.secret, time.Hour)
	if err != nil{
		w.WriteHeader(500)
		return
	}
	type Response struct{
		Token string `json:"token"`
	}
	res := Response{
		Token: accessToken,
	}
	data, err := json.Marshal(&res)
	if err != nil {
		log.Println(err)
		w.WriteHeader(500)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(200)
	w.Write(data)
}