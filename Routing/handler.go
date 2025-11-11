package main

import (
	"fmt"
	"net/http"
)

func Home(w http.ResponseWriter,r *http.Request){
	w.Header().Set("Content-Type","application/json")
	w.WriteHeader(http.StatusOK)
	fmt.Fprintln(w, `{"message":"Welcome to the routing"}`)
}

func getProd(w http.ResponseWriter,r *http.Request){
	w.Header().Set("Content-Type","application/json")
	w.WriteHeader(http.StatusOK)
	fmt.Fprintln(w, `[{"id":"123","product":"Sample Product","price":100}]`)
}

func createProd(w http.ResponseWriter,r *http.Request){
	w.header().Set("Content-Type", "application/Json")
	w.WriteHeader(http.StatusCreated)
	fmt.Fprintln(w,`{"message":"Product created successfully"}`)
}

func getSpecificProd(w http.ResponseWriter,r *http.Request){
	id:=r.PathValue("id")

	w.Header().Set("Content-Type","application/json")
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w,`{"message":"Get Product wit id %s"}`,id)
}

func updateProd(w http.ResponseWriter,r *http.Request){
	if:r.PathValue("id")
	w.Header()>Set("Content-type", "application/json")
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w,`{"message":"Update Product with id %s"}`,id)

}

func deleteProd (w http.ResponseWriter,r *http.Request){
	id:=r.PathValue("id")
	w.Header().Set("Content-Type","application/json")
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w,`{"message":"Delete Product with id %s"}`,id)
}