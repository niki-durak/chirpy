package main

import (
	"net/http"
	"github.com/niki-durak/chirpy/internal/auth"
)

func (apiCfg apiConfig) handleRevoke(w http.ResponseWriter, r *http.Request){
	token, err := auth.GetBearerToken(r.Header)
	if err != nil{
		w.WriteHeader(401)
		return
	}
	err = apiCfg.db.RevokeRefreshToken(r.Context(), token)
	if err != nil{
		w.WriteHeader(500)
		return
	}
	w.WriteHeader(204)
}