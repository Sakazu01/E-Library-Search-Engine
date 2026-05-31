package route

import (
	"log"
	"net/http"

	view "github.com/IRK-23/algeo2-questioning-reality/src/backend/app/views"
)

func InitializeRoutes() {
	log.Println("Initializing Routes...")
	// Handle file server
	fileServer := func(prefix, dir string) {
		http.Handle(prefix, http.StripPrefix(prefix, http.FileServer(http.Dir(dir))))
	}

	fileServer("/css/", "src/frontend/css")
	fileServer("/js/", "src/frontend/js")
	fileServer("/resources/", "src/frontend/resources")
	fileServer("/data/", "data")

	// Handle web view
	http.HandleFunc("/{$}", view.IndexPageView)
	http.HandleFunc("/search/", view.SearchPageView)
	http.HandleFunc("/book/{id}/{title}", view.BookPageView)
	http.HandleFunc("/about/", view.AboutPageView)
}
