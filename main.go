package main

import (
	"fmt"
	"log"
	"net/http"
	"PostgresGo/router"
)

func main() {
	r:= router.Router()
	fmt.Println("Strating server on the port 8080...")
	log.Fatal(http.ListenAndServe(":8080",r))
}