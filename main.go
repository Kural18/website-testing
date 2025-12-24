package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os/exec"
)

type Request struct {
	URL string `json:"url"`
}

type Result struct {
	Status string   `json:"status"`
	Errors []string `json:"errors"`
}

func analyzeHandler(w http.ResponseWriter, r *http.Request) {
	var req Request
	json.NewDecoder(r.Body).Decode(&req)
	log.Println("got the request")

	cmd := exec.Command("node", "test.js", req.URL)
	output, err := cmd.CombinedOutput()
	log.Println("output is ", output)
	log.Println("req is ", req)

	errors := []string{}
	if err != nil {
		errors = append(errors, err.Error())
	}

	if len(output) > 0 {
		errors = append(errors, string(output))
	}
	log.Println("errors is ", errors)

	res := Result{
		Status: "completed",
		Errors: errors,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(res)
}

func main() {
	http.HandleFunc("/analyze", analyzeHandler)
	log.Println("Server running on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
