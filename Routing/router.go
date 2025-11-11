package routing

import (
	"net/http"
)

func NewRouter() *http.ServeMux {
	r := http.NewServeMux()

	r.HandleFunc("GET /", Home)
	r.HandleFunc("GET /product", getProd)
	r.HandleFunc("POST /product",createProd)
	r.HandleFunc("GET /product/{id}", getSpecificProd)
	r.HandleFunc("PUT /product/{id}", updateProd)
	r.HandleFunc("DELETE /product/{id}", deleteProd)
	return r
}