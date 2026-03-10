package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
)

type Pair struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// Response represents the JSON response structure
type Response struct {
	Variables []Pair `json:"variables"`
}

// handleVars handles the /vars endpoint
func handleVars(w http.ResponseWriter, r *http.Request) {
	// Only allow GET requests
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Get the 'name' query parameters
	names := r.URL.Query()["name"]

	// Create response map
	variables := make([]Pair, 0)

	log.Println("Env variables")
	log.Println("=======================================")

	// Read environment variables for each name provided
	for _, name := range names {
		if name != "" {
			value := os.Getenv(name)
			log.Printf("%s=\"%s\"\n", name, value)
			variables = append(variables, Pair{Name: name, Value: value})
		}
	}

	log.Println("=======================================")

	// Create response
	response := Response{
		Variables: variables,
	}

	// Set response header
	w.Header().Set("Content-Type", "application/json")

	// Encode and send response
	if err := json.NewEncoder(w).Encode(response); err != nil {
		http.Error(w, "Error encoding response", http.StatusInternalServerError)
		return
	}
}

func main() {
	// Register handler
	http.HandleFunc("/vars", handleVars)

	port := "9090"

	addr := ":" + port
	log.Printf("Starting server on %s", addr)

	// Start server
	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
