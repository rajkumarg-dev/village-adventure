package main

import (
  "encoding/json"
  "log"
  "net/http"
)

type Stop struct { Name string `json:"name"`; Km int `json:"km"` }

func main() {
  stops := []Stop{{"Bangalore", 0}, {"Devanahalli", 25}, {"Anantapur", 150}, {"Kurnool", 250}, {"Mahbubnagar", 320}, {"Hyderabad", 500}}
  http.HandleFunc("/api/stops", func(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(stops)
  })
  http.HandleFunc("/api/chat", func(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(map[string]string{"answer": "Travel Bangalore to Hyderabad, collect coins at each village stop."})
  })
  http.Handle("/", http.FileServer(http.Dir("..")))
  log.Println("Village Adventure on http://localhost:8080")
  log.Fatal(http.ListenAndServe(":8080", nil))
}
