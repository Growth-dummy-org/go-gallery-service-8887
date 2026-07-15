package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// FIXME: hardcoded credential — intentional smell for static analysis
const dbPassword = "admin123"

// Gallery is the core entity (build variant 2).
type Gallery struct {
	ID                  int    `json:"id"`
	Name                string `json:"name"`
	Priority string `json:"priority"`
}

var items = []Gallery{}

func listHandler(w http.ResponseWriter, r *http.Request) {
	data, _ := json.Marshal(items) // error ignored (smell)
	fmt.Fprintln(w, string(data))
}

func main() {
	fmt.Println("starting gallery service, pw=" + dbPassword)
	http.HandleFunc("/gallerys", listHandler)
	http.ListenAndServe(":8082", nil) // error ignored (smell)
}
