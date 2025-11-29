package main

import (
	"encoding/json"
	"log"
	"math/rand"
	"net/http"
	"strconv"
	"sync"
	"time"

	"go-mines/internal/game"
)

type storedGame struct {
	b    *game.Board
	mu   sync.Mutex
	Over bool
}

var (
	store   = map[string]*storedGame{}
	storeMu sync.Mutex
)

func main() {
	rand.Seed(time.Now().UnixNano())
	fs := http.FileServer(http.Dir("./web"))
	http.Handle("/", fs)
	http.HandleFunc("/api/new", handleNew)
	http.HandleFunc("/api/reveal", handleReveal)
	http.HandleFunc("/api/flag", handleFlag)

	addr := ":8080"
	log.Printf("starting server at %s", addr)
	log.Fatal(http.ListenAndServe(addr, nil))
}

func handleNew(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	wStr := q.Get("w")
	hStr := q.Get("h")
	mStr := q.Get("m")
	width := 10
	height := 8
	mines := 10
	if wStr != "" {
		if v, err := strconv.Atoi(wStr); err == nil {
			width = v
		}
	}
	if hStr != "" {
		if v, err := strconv.Atoi(hStr); err == nil {
			height = v
		}
	}
	if mStr != "" {
		if v, err := strconv.Atoi(mStr); err == nil {
			mines = v
		}
	}
	b := game.NewBoard(width, height, mines)
	id := randString(8)
	storeMu.Lock()
	store[id] = &storedGame{b: b}
	storeMu.Unlock()
	resp := map[string]any{"id": id, "board": b.View(false)}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func handleReveal(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID string `json:"id"`
		X  int    `json:"x"`
		Y  int    `json:"y"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	storeMu.Lock()
	sg, ok := store[req.ID]
	storeMu.Unlock()
	if !ok {
		http.Error(w, "game not found", http.StatusNotFound)
		return
	}
	sg.mu.Lock()
	defer sg.mu.Unlock()
	if sg.Over {
		// reveal mines
		json.NewEncoder(w).Encode(map[string]any{"board": sg.b.View(true), "over": true})
		return
	}
	hit, _, err := sg.b.Reveal(req.X, req.Y)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if hit {
		sg.Over = true
	}
	json.NewEncoder(w).Encode(map[string]any{"board": sg.b.View(sg.Over), "over": sg.Over})
}

func handleFlag(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID string `json:"id"`
		X  int    `json:"x"`
		Y  int    `json:"y"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	storeMu.Lock()
	sg, ok := store[req.ID]
	storeMu.Unlock()
	if !ok {
		http.Error(w, "game not found", http.StatusNotFound)
		return
	}
	sg.mu.Lock()
	defer sg.mu.Unlock()
	if sg.Over {
		json.NewEncoder(w).Encode(map[string]any{"board": sg.b.View(true), "over": true})
		return
	}
	if err := sg.b.ToggleFlag(req.X, req.Y); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	json.NewEncoder(w).Encode(map[string]any{"board": sg.b.View(false), "over": false})
}

func randString(n int) string {
	letters := []rune("abcdefghijklmnopqrstuvwxyz0123456789")
	b := make([]rune, n)
	for i := range b {
		b[i] = letters[rand.Intn(len(letters))]
	}
	return string(b)
}
