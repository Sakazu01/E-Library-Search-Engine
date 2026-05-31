package core

import (
	"encoding/json"
	"errors"
	"log"
	"math"
	"os"
	"sort"
	"time"

	"gonum.org/v1/gonum/mat"
)

type PCAModel struct {
	MeanVector      *mat.Dense
	EigenVector     *mat.Dense
	ProjectedMatrix *mat.Dense
}

type SearchResult struct {
	Index    int
	Distance float64
}

type JsonablePCAModel struct {
	MeanVector      [][]float64 `json:"MeanVector"`
	EigenVector     [][]float64 `json:"EigenVector"`
	ProjectedMatrix [][]float64 `json:"ProjectedMatrix"`
}

// FitPCA melatih model PCA dari dataset gambar mentah.
// Dipanggil saat server start (LoadDataset).
func FitPCA(images []*mat.Dense, k int) (*PCAModel, error) {
	if len(images) == 0 {
		return nil, errors.New("dataset kosong")
	}
	var startTime time.Time
	startTime = time.Now()
	log.Println("Computing mean vectors...")
	meanVec, err := MeanVector(images)
	if err != nil {
		return nil, err
	}
	log.Println("Finished computing in: ", time.Since(startTime).Seconds(), " seconds")
	
	startTime = time.Now()
	log.Println("Normalizing dataset...")
	X, err := NormalizeDataset(images, meanVec)
	if err != nil {
		return nil, err
	}
	log.Println("Finished computing in: ", time.Since(startTime).Seconds(), " seconds")
	
	startTime = time.Now()
	log.Println("Computing U in SVD...")
	eigenfaces := ComputeUinSVD(X, k)
	log.Println("Finished computing in: ", time.Since(startTime).Seconds(), " seconds")

	log.Println("Computing the final result...")
	// c_i = U^T * x'_i
	n := len(images)
	_, kEigen := eigenfaces.Dims()
	projected := mat.NewDense(kEigen, n, nil)
	projected.Mul(eigenfaces.T(), X)

	return &PCAModel{
		MeanVector:      meanVec,
		EigenVector:     eigenfaces,
		ProjectedMatrix: projected,
	}, nil
}

// FindSimilarImages mencari gambar termirip dari database.
// Dipanggil saat fitur pencarian gambar.
func (model *PCAModel) FindSimilarImages(queryVec *mat.Dense, topK int) []SearchResult {
	datasetVecs := model.ProjectedMatrix
	queryVec = model.ProjectImage(queryVec)

	_, nImages := datasetVecs.Dims()
	results := make([]SearchResult, nImages)

	for j := 0; j < nImages; j++ {
		coefs := datasetVecs.ColView(j)

		coefsDense := mat.NewDense(coefs.Len(), 1, nil)
		coefsDense.Copy(coefs)

		dist := EuclideanDistance(queryVec, coefsDense)

		results[j] = SearchResult{
			Index:    j,
			Distance: dist,
		}
	}

	// Sort Ascending (semakin kecil jarak semakin mirip)
	sort.Slice(results, func(i, j int) bool {
		return results[i].Distance < results[j].Distance
	})

	if topK > len(results) {
		topK = len(results)
	}

	return results[:topK]
}

// Helper
func (model *PCAModel) ProjectImage(image *mat.Dense) *mat.Dense {
	// x'_q = x_q - mu
	normalized := mat.NewDense(model.MeanVector.RawMatrix().Rows, 1, nil)
	normalized.Sub(image, model.MeanVector)

	// c_q = U^T * x'_q
	_, k := model.EigenVector.Dims()
	vectorCoef := mat.NewDense(k, 1, nil)
	vectorCoef.Mul(model.EigenVector.T(), normalized)

	return vectorCoef
}

func MeanVector(vectors []*mat.Dense) (*mat.Dense, error) {
	if len(vectors) == 0 {
		return nil, errors.New("dataset kosong, tidak bisa hitung mean")
	}

	r, c := vectors[0].Dims()
	N := float64(len(vectors))

	sumVector := mat.NewDense(r, c, nil)

	for _, vec := range vectors {
		sumVector.Add(sumVector, vec)
	}

	sumVector.Scale(1.0/N, sumVector)

	return sumVector, nil
}

// --- Helper ---

func NormalizeDataset(vectors []*mat.Dense, mean *mat.Dense) (*mat.Dense, error) {
	if len(vectors) == 0 {
		return nil, errors.New("dataset kosong")
	}

	r, _ := vectors[0].Dims()
	n := len(vectors)

	X := mat.NewDense(r, n, nil)

	tempVec := mat.NewDense(r, 1, nil)

	for j, vec := range vectors {
		tempVec.Sub(vec, mean)
		for i := 0; i < r; i++ {
			val := tempVec.At(i, 0)
			X.Set(i, j, val)
		}
	}

	return X, nil
}

func EuclideanDistance(vecA, vecB *mat.Dense) float64 {
	rows, _ := vecA.Dims()

	r2, _ := vecB.Dims()
	if rows != r2 {
		return -9999
	}

	sumSq := 0.0
	for i := 0; i < rows; i++ {
		valA := vecA.At(i, 0)
		valB := vecB.At(i, 0)

		diff := valA - valB
		sumSq += diff * diff
	}

	return math.Sqrt(sumSq)
}

func SavePCAModel(path string, model *PCAModel) error {
	jsonable := JsonablePCAModel{
		MeanVector:      ConvertDenseTo2D(model.MeanVector),
		EigenVector:     ConvertDenseTo2D(model.EigenVector),
		ProjectedMatrix: ConvertDenseTo2D(model.ProjectedMatrix),
	}

	hasil, _ := json.Marshal(&jsonable)
	os.WriteFile(path, hasil, 0755)
	return nil
}

func LoadPCAModel(path string) (*PCAModel, error) {
	file, _ := os.ReadFile(path)

	var model JsonablePCAModel
	err := json.Unmarshal(file, &model)
	if err != nil {
		return nil, err
	}

	return &PCAModel{
		MeanVector:      Convert2DtoDense(model.MeanVector),
		EigenVector:     Convert2DtoDense(model.EigenVector),
		ProjectedMatrix: Convert2DtoDense(model.ProjectedMatrix),
	}, nil
}
