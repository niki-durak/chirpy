package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
)

func (cfg *apiConfig) middlewareMetricsInc(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cfg.fileserverHits.Add(1)
		next.ServeHTTP(w, r)
	})
}

func (cfg *apiConfig) handleMetrics(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(fmt.Sprintf(`
<html>
  <body>
    <h1>Welcome, Chirpy Admin</h1>
    <p>Chirpy has been visited %d times!</p>
  </body>
</html>`, cfg.fileserverHits.Load())))
}

// func (cfg *apiConfig) handleReset(w http.ResponseWriter, r *http.Request) {
// 	cfg.fileserverHits.Store(0)
// 	w.WriteHeader(http.StatusOK)
// }

func handleValidate(w http.ResponseWriter, r *http.Request) {
	type bodyReq struct {
		Body string `json:"body"`
	}
	type errorReq struct {
		Error string `json:"error"`
	}
	type cleanedBodyReq struct {
		CleanedBody string `json:"cleaned_body"`
	}
	decoder := json.NewDecoder(r.Body)
	bod := bodyReq{}
	err := decoder.Decode(&bod)
	if err != nil {
		log.Println(err)
		w.WriteHeader(500)
		return
	}

	if len(bod.Body) <= 140 {
		cleanedBody  := cleanedBodyReq{
			CleanedBody: replaceBadWords(bod.Body),
		}
		data, err := json.Marshal(cleanedBody)
		if err != nil {
			log.Println(err)
			w.WriteHeader(500)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(200)
		w.Write(data)
	} else {
		errResp := errorReq{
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


func replaceBadWords(s string) string {
	ns := strings.Split(s, " ")
	for i, word := range ns {
		lower := strings.ToLower(word)
		if lower == "kerfuffle" || lower == "sharbert" || lower == "fornax" {
			ns[i] = "****"
		}
	}
	return strings.Join(ns, " ")
}