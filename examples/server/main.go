// Command server runs the v-star HTTP API on :8080 for the api-clients examples.
package main

import (
	"log"
	"net/http"

	"github.com/lubasinkal/v-star/pkg/server"
)

func main() {
	srv := server.New(":8080")
	log.Println("listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", srv.Handler()))
}
