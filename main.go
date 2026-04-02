package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

// getEnv tagastab keskkonnamuutuja väärtuse või vaikimisi määratud väärtuse, kui muutujat ei leita.
func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}

func main() {
	// 1. Konfiguratsiooni laadimine keskkonnamuutujatest.
	port := getEnv("PORT", "8000")
	respMsg := getEnv("RESPONSE_MESSAGE", "Service request succeeded!")
	allowOrigin := getEnv("ALLOW_ORIGIN", "*")

	mux := http.NewServeMux()

	// 2. HTTP teenuse otspunktide (endpoints) defineerimine.
	
	// Peamine otspunkt, mis tagastab konfigureeritud sõnumi.
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		start := time.Now()
		
		// Seadistame CORS päise ja saadame vastuse.
		w.Header().Set("Access-Control-Allow-Origin", allowOrigin)
		w.Write([]byte(respMsg))
		
		// Logime päringu meetodi, tee, staatuse koodi ja kestuse.
		log.Printf("MEETOD: %s | TEE: %s | STAATUS: 200 | KESTUS: %s", r.Method, r.URL.Path, time.Since(start))
	})

	// Health check otspunkt teenuse elujõulisuse kontrollimiseks.
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	})

	// Ready check otspunkt, mis näitab, kas teenus on valmis päringuid vastu võtma.
	mux.HandleFunc("/ready", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ready"))
	})

	server := &http.Server{
		Addr:    ":" + port,
		Handler: mux,
	}

	// 3. Kanali loomine operatsioonisüsteemi signaalide (SIGINT, SIGTERM) püüdmiseks.
	// See on vajalik teenuse korrektseks seiskamiseks (Graceful Shutdown).
	done := make(chan os.Signal, 1)
	signal.Notify(done, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)

	// Käivitame serveri eraldi gorutiinis, et see ei blokeeriks peamist lõime.
	go func() {
		log.Printf("Server käivitatud pordil %s", port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Viga serveri käivitamisel: %s\n", err)
		}
	}()

	// Ootame seiskamissignaali saabumist.
	<-done
	log.Print("Serveri seiskamine algas...")

	// 4. Serveri viisakas seiskamine 5-sekundilise ooteajaga pooleliolevate päringute lõpetamiseks.
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Serveri seiskamine ebaõnnestus: %+v", err)
	}
	log.Print("Server suleti korrektselt")
}