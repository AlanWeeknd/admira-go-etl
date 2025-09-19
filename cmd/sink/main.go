package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
)

func verify(sig string, body []byte, secret string) bool {
	h := hmac.New(sha256.New, []byte(secret))
	h.Write(body)
	expected := hex.EncodeToString(h.Sum(nil))
	return hmac.Equal([]byte(sig), []byte(expected))
}

func main() {
	secret := os.Getenv("SINK_SECRET")
	if secret == "" { secret = "admira_secret_example" }
	mux := http.NewServeMux()
	mux.HandleFunc("/collect", func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		sig := r.Header.Get("X-Signature")
		ok := verify(sig, b, secret)
		log.Printf("sink received len=%d verified=%v", len(b), ok)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(fmt.Sprintf("{\"ok\": %v, \"received\": %d}", ok, len(b))))
	})
	port := os.Getenv("PORT")
	if port == "" { port = "9090" }
	log.Printf("sink on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
