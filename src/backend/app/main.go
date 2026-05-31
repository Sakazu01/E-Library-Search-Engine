package main

import (
	// "fmt"
	// "html/template"
	"log"
	"net/http"

	"github.com/IRK-23/algeo2-questioning-reality/src/backend/app/models"
	"github.com/IRK-23/algeo2-questioning-reality/src/backend/app/routes"
)

func main() {
	model.LoadBooks()
	model.LoadModel()

	route.InitializeRoutes()
 
	log.Println("Server Served!")
	http.ListenAndServe(":8080", nil)
}
