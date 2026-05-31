package model

import (
	"encoding/json"
	"log"
	"time"

	// "net/http"
	"os"
	"sort"

	"github.com/IRK-23/algeo2-questioning-reality/src/backend/core"
	"gonum.org/v1/gonum/mat"
	// "gonum.org/v1/gonum/mat"
)

type Book struct {
	ID    int
	Title string `json:"title"`
	Cover string `json:"cover"`
	Text  string `json:"txt"`
}

var Books []Book
var TrainedLSA *core.LSAModel
var TrainedPCA *core.PCAModel

func LoadBooks() {
	startTime := time.Now()
	log.Println("Loading books...")
	bookData, err := os.ReadFile("data/mapper.json")
	if err != nil {
		log.Fatalf("Failed to read file: %v\n", err)
	}

	tempBooks := make(map[int]Book)
	err = json.Unmarshal(bookData, &tempBooks)
	if err != nil {
		log.Fatalf("Failed to unmarshal JSON: %v\n", err)
	}

	Books = make([]Book, 0)
	for key, value := range tempBooks {
		var book = value
		book.ID = key
		Books = append(Books, book)
	}

	sort.Slice(Books, func(i int, j int) bool {
		return Books[i].ID < Books[j].ID
	})
	log.Println("Load Books finished in ", time.Since(startTime), " seconds!")
}

func LoadModel() {
	startTime := time.Now()
	log.Println("Loading models...")
	if _, err := os.Stat("data/model"); os.IsNotExist(err) {
		os.Mkdir("data/model", 0755)
		log.Printf("Making directory: data/model/")
	}
	if _, err := os.Stat("data/model/lsa.json"); os.IsNotExist(err) {
		log.Printf("Model doesn't exist in: data/model/lsa.json")
		log.Printf("Start training LSA model...")
		startLSA := time.Now()
		var textDocuments []string
		for _, book := range Books {
			textData, err := os.ReadFile("data/" + book.Text)
			if err != nil {
				log.Fatalf("Failed to read file: %v\n", err)
			}
			textDocuments = append(textDocuments, string(textData))
		}
		TrainedLSA, err = core.FitLSA(textDocuments, 100)
		if err != nil {
			log.Fatalf("Failed to train LSA: %v\n", err)
		} else {
			log.Println("Finished training in: ", time.Since(startLSA).Seconds(), " seconds")
			log.Println("Saving LSA model in data/model/lsa.json...")
			err = core.SaveLSAModel("data/model/lsa.json", TrainedLSA)
			if err != nil {
				log.Fatalf("Failed to save LSA model: %v\n", err)
			}
		}
	} else {
		log.Println("Trained LSA found. Loading the LSA Model...")
		TrainedLSA, err = core.LoadLSAModel("data/model/lsa.json")
		if err != nil {
			log.Fatalf("Failed to load LSA: %v\n", err)
		} else {
			log.Println("Load LSA success!")
		}
	}
	if _, err := os.Stat("data/model/pca.json"); os.IsNotExist(err) {
		log.Printf("Model doesn't exist in: data/model/pca.json")
		log.Printf("Start training PCA model...")
		startPCA := time.Now()
		var imageVectors []*mat.Dense
		for _, book := range Books {
			vec, err := core.LoadImageAsVector("data/" + book.Cover)
			if err != nil {
				log.Fatalf("Failed to convert image to vector: %v\n", err)
			}
			imageVectors = append(imageVectors, vec)
		}
		TrainedPCA, err = core.FitPCA(imageVectors, 100)
		if err != nil {
			log.Fatalf("Failed to train LSA: %v\n", err)
		} else {
			log.Println("Finished training in: ", time.Since(startPCA).Seconds())
			log.Println("Saving PCA model in data/model/pca.json...")
			err = core.SavePCAModel("data/model/pca.json", TrainedPCA)
			if err != nil {
				log.Fatalf("Failed to save PCA model: %v\n", err)
			}
		}
	} else {
		log.Println("Trained PCA found. Loading the PCA Model...")
		TrainedPCA, err = core.LoadPCAModel("data/model/pca.json")
		if err != nil {
			log.Fatalf("Failed to load PCA: %v\n", err)
		} else {
			log.Println("Load PCA success!")
		}
	}
	log.Println("Load models finished in ", time.Since(startTime), " seconds!")
}