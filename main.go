package main

import (
	"go-web-native/config"
	"go-web-native/routes"
	"log"
	"net/http"
)

func main() {

	config.ConnectDB()
	routes.WebRoutes()

	log.Println("server running on port 3000")
	log.Fatal(http.ListenAndServe(":3000", nil))
}
