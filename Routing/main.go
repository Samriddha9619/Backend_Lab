package main

import (
	"fmt"
	"net/http"
)

func main() {
	router := NewRouter()
	fmt.Println("Server is running on port 8000")
	if err := http.ListenAndServe(":8000", router); err != nil {
		fmt.Println("server error:", err)
	}
}