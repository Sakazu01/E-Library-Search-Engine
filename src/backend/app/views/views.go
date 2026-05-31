package view

import (
	"bytes"
	"encoding/base64"
	"html/template"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	model "github.com/IRK-23/algeo2-questioning-reality/src/backend/app/models"
)

const PAGESIZE = 12
const RECOMENDEDBOOK = 5
const SEARCHEDBOOK = 12

func kebabCase(s string) string {
	s = regexp.MustCompile("[^a-zA-Z0-9_ -]+").ReplaceAllString(s, "")
	s = strings.ReplaceAll(s, "_", "-")
	s = strings.ReplaceAll(s, " ", "-")
	if len(s) > 0 {
		s = strings.ToLower(s)
	}
	return s
}

func IndexPageView(w http.ResponseWriter, r *http.Request) {
	type Data struct {
		Page    int
		MaxPage int
		Books   []model.Book
	}
	funcMap := template.FuncMap{
		"inc": func(i int) int {
			return i + 1
		},
		"dec": func(i int) int {
			return i - 1
		},
		"kebab": kebabCase,
	}
	t := template.Must(template.New("").Funcs(funcMap).ParseFiles(
		"src/frontend/layout/navbar.html",
		"src/frontend/layout/footer.html",
		"src/frontend/base.html",
		"src/frontend/component/page-button.html",
		"src/frontend/component/next-page-button.html",
		"src/frontend/component/prev-page-button.html",
		"src/frontend/component/page-button-active.html",
		"src/frontend/component/page-input.html",
		"src/frontend/component/search-bar.html",
		"src/frontend/views/index.html", // Main content
	))

	if r.Method == "GET" {
		var data Data
		if r.FormValue("page") == "" {
			data.Page = 1
		} else {
			data.Page, _ = strconv.Atoi(r.FormValue("page"))
		}
		data.MaxPage = (len(model.Books) + PAGESIZE - 1) / PAGESIZE
		data.Books = model.GetBooksPage(PAGESIZE, data.Page)
		t.ExecuteTemplate(w, "base", data)
	} else {
		t.ExecuteTemplate(w, "base", nil)
	}
}

func SearchPageView(w http.ResponseWriter, r *http.Request) {
	type Data struct {
		IsSearchTitle    bool
		IsSearchDocument bool
		IsSearchImage    bool
		SearchTitle      string
		SearchDocument   string
		SearchImage      string
		ImageType        string
		Page             int
		MaxPage          int
		Books            []model.Book
	}
	funcMap := template.FuncMap{
		"inc": func(i int) int {
			return i + 1
		},
		"dec": func(i int) int {
			return i - 1
		},
		"kebab": kebabCase,
	}
	t := template.Must(template.New("").Funcs(funcMap).ParseFiles(
		"src/frontend/layout/navbar.html",
		"src/frontend/layout/footer.html",
		"src/frontend/base.html",
		"src/frontend/component/page-button.html",
		"src/frontend/component/next-page-button.html",
		"src/frontend/component/prev-page-button.html",
		"src/frontend/component/page-button-active.html",
		"src/frontend/component/page-input.html",
		"src/frontend/component/search-bar.html",
		"src/frontend/views/search.html", // Main content
	))

	println(r.Method)
	var data Data
	switch r.Method {
	case "GET":
		if r.FormValue("page") == "" {
			data.Page = 1
		} else {
			data.Page, _ = strconv.Atoi(r.FormValue("page"))
		}

		data.IsSearchTitle = r.FormValue("title") != ""
		if data.IsSearchTitle {
			data.SearchTitle = r.FormValue("title")
			titles := model.SearchTitle(data.SearchTitle)
			data.Books = model.PageBooks(PAGESIZE, data.Page, titles)
			data.MaxPage = (len(titles) + PAGESIZE - 1) / PAGESIZE
		}

		t.ExecuteTemplate(w, "base", data)

	case "POST":
		err := r.ParseMultipartForm(32 << 20)
		if err != nil {
			http.Error(w, "Failed to parse multipart form", http.StatusBadRequest)
			return
		}

		var buf bytes.Buffer
		file, header, err := r.FormFile("text-upload")
		data.IsSearchDocument = file != nil

		if err == nil && data.IsSearchDocument {
			defer file.Close()
			io.Copy(&buf, file)

			document := buf.String()
			data.Books = model.GetRecomendedBooks(document, SEARCHEDBOOK, false)

			data.SearchDocument = header.Filename
			buf.Reset()
		}

		file, header, err = r.FormFile("image-upload")
		data.IsSearchImage = file != nil

		if err == nil && data.IsSearchImage {
			defer file.Close()
			io.Copy(&buf, file)

			data.SearchImage = base64.StdEncoding.EncodeToString(buf.Bytes())
			filename := strings.Split(header.Filename, ".")
			data.ImageType = filename[len(filename)-1]

			data.Books = model.SearchWithImage(buf.Bytes(), SEARCHEDBOOK, data.ImageType)
			buf.Reset()
		}

		t.ExecuteTemplate(w, "base", data)

	default:
		t.ExecuteTemplate(w, "base", nil)
	}
}

func BookPageView(w http.ResponseWriter, r *http.Request) {
	type Data struct {
		Page            int
		MaxPage         int
		Book            model.Book
		BookContent     string
		RecomendedBooks []model.Book
	}
	funcMap := template.FuncMap{
		"inc": func(i int) int {
			return i + 1
		},
		"dec": func(i int) int {
			return i - 1
		},
		"kebab": kebabCase,
	}
	t := template.Must(template.New("").Funcs(funcMap).ParseFiles(
		"src/frontend/layout/navbar.html",
		"src/frontend/layout/footer.html",
		"src/frontend/base.html",
		"src/frontend/component/page-button.html",
		"src/frontend/component/page-button-active.html",
		"src/frontend/component/page-input.html",
		"src/frontend/views/book.html", // Main content
	))

	if r.Method == "GET" {
		var data Data
		if r.FormValue("page") == "" {
			data.Page = 1
		} else {
			data.Page, _ = strconv.Atoi(r.FormValue("page"))
		}
		id, _ := strconv.Atoi(r.PathValue("id"))
		data.Book = model.GetBookByID(id)
		data.BookContent = model.GetBookText(id)
		data.RecomendedBooks = model.GetRecomendedBooks(model.GetBookText(id), RECOMENDEDBOOK, true)
		t.ExecuteTemplate(w, "base", data)
	} else {
		t.ExecuteTemplate(w, "base", nil)
	}
}

func AboutPageView(w http.ResponseWriter, r *http.Request) {
	t := template.Must(template.ParseFiles(
		"src/frontend/layout/navbar.html",
		"src/frontend/layout/footer.html",
		"src/frontend/base.html",
		"src/frontend/views/about.html", // Main content
	))

	t.ExecuteTemplate(w, "base", nil)
}
