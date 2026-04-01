package main

import (
	"fmt"
	"log"

	"murni/config"
	"murni/routes"
	"net/http"
)

func main() {
	config.LoadDB()
	defer config.DB.Close()
	mux := http.NewServeMux()
	routes.MapRoutes(mux)

	//http.HandleFunc("/login", controllers.LoginHandler)
	//http.HandleFunc("/personal", controllers.PersonalHandler)

	fmt.Println("Server Aktif di Port :8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
