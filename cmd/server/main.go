package main

import (
	"fmt"
	"net/http"

	"github.com/emarkees/internal/routes"
)

func main() {
	r := routes.Routers()

	http.ListenAndServe(":3000", r)
}