package model

import (
	"log"
	"strconv"
	"time"

	// "net/http"
	"os"
	"slices"

	"github.com/IRK-23/algeo2-questioning-reality/src/backend/core"
	// "gonum.org/v1/gonum/mat"
)

func GetBooksPage(count int, page int) []Book {
	start := max(0, count*(page-1))
	end := min(len(Books), count*page)

	if start >= len(Books) || end <= 0 {
		return []Book{}
	} else {
		bookData := make([]Book, 0, end-start)
		for i := start; i < end; i++ {
			bookData = append(bookData, Books[i])
		}
		return bookData
	}
}

func PageBooks(count int, page int, books []Book) []Book {
	start := max(0, count*(page-1))
	end := min(len(books), count*page)

	if start >= len(books) || end <= 0 {
		return []Book{}
	} else {
		bookData := make([]Book, 0, end-start)
		for i := start; i < end; i++ {
			bookData = append(bookData, books[i])
		}
		return bookData
	}
}

func GetBookByID(bookID int) Book {
	index, found := slices.BinarySearchFunc(Books, bookID, func(book Book, i int) int { return book.ID - i })
	if found {
		return Books[index]
	} else {
		return Book{ID: -1}
	}
}

func GetRecomendedBooks(query string, count int, skipOne bool) []Book {
	startTime := time.Now();
	if skipOne {
		count++;
	}
	var books = make([]Book, 0, count)
	results := TrainedLSA.SearchDocuments(query, count)
	println("Similiarity:")
	for i := range results {
		if (skipOne) {
			skipOne = false;
			continue
		}
		books = append(books, Books[results[i].Index])
		println(results[i].Index, strconv.FormatFloat(results[i].Similarity, 'f', 6, 64))
	}
	log.Println("Time to get recommended books: ", time.Since(startTime))
	return books
}

func SearchTitle(title string) []Book {
	startTime := time.Now();
	var result []Book
	log.Println("Searching for " + title)
	kmp := core.MakeKMP(title)
	for _, book := range Books {
		if core.MatchSubstring(book.Title, kmp) != -1 {
			result = append(result, book)
		}
	}
	log.Println("Result: " + string(rune(len(result))) + " match")
	log.Println("Time to get books by title: ", time.Since(startTime))
	return result
}

func SearchWithImage(imageData []byte, count int, imageType string) []Book {
	startTime := time.Now();
	imageVector, _ := core.ByteArrayToVector(imageData, imageType)
	results := TrainedPCA.FindSimilarImages(imageVector, count)

	bookData := make([]Book, 0, count)
	println("Distance:")
	for i := range count {
		bookData = append(bookData, Books[results[i].Index])
		println(results[i].Index, strconv.FormatFloat(results[i].Distance, 'f', 6, 64))
	}
	log.Println("Time to get books by image: ", time.Since(startTime))
	return bookData
}

func GetBookText(bookID int) string {
	index, found := slices.BinarySearchFunc(Books, bookID, func(book Book, i int) int { return book.ID - i })
	println(found)
	if found {
		var textData []byte
		textData, err := os.ReadFile("data/" + Books[index].Text)
		if err != nil {
			log.Fatalln(err.Error())
			return ""
		} else {
			return string(textData)
		}
	} else {
		return ""
	}
}

func GetBookImage(bookID int) []byte {
	index, found := slices.BinarySearchFunc(Books, bookID, func(book Book, i int) int { return book.ID - i })
	println(found)
	if found {
		var imageData []byte
		imageData, err := os.ReadFile("data/" + Books[index].Text)
		if err != nil {
			log.Fatalln(err.Error())
			return nil
		} else {
			return imageData
		}
	} else {
		return nil
	}
}
