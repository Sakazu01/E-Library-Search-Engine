package core

import (
	"encoding/json"
	"math"
	"os"
	"sort"

	"gonum.org/v1/gonum/mat"
)

type LSAModel struct {
	Vocabulary map[string]int // Mapping kata -> indeks baris
	IDFVector  []float64      // Vektor bobot IDF per kata
	U          *mat.Dense     // Matriks Term-Topic (m x k)
	D          *mat.Dense     // Matriks Document-Topic (n x k) -> Representasi Dokumen (D)
}

type JsonableLSAModel struct {
	Vocabulary map[string]int `json:"Vocabulary"` // Mapping kata -> indeks baris
	IDFVector  []float64      `json:"IDFVector"`  // Vektor bobot IDF per kata
	U          [][]float64    `json:"U"`          // Matriks Term-Topic (m x k)
	D          [][]float64    `json:"D"`          // Matriks Document-Topic (n x k) -> Representasi Dokumen (D)
}

type DocResult struct {
	Index      int
	Similarity float64
}

// FitLSA melatih model LSA dari teks.
// Dipanggil saat server start (LoadDataset).
func FitLSA(docs []string, k int) (*LSAModel, error) {
	rawMatrix, vocabMap := BuildTermDocumentMatrix(docs)
	A, idfVec := ComputeTFIDF(rawMatrix)
	U := ComputeUinSVD(A, k)

	/* D = V_k * Sigma_k,
	   A = U * sigma * V_T,
	   A_T * U = (U * sigma * V_T)_T * U
	   		   = V * sigma_T * U_T * U
			   = V * sigma
			   = D 						*/

	_, nDocs := A.Dims()
	_, k = U.Dims()

	D := mat.NewDense(nDocs, k, nil)
	D.Mul(A.T(), U)

	for i := 0; i < nDocs; i++ {
		sumSq := 0.0
		for j := 0; j < k; j++ {
			val := D.At(i, j)
			sumSq += val * val
		}
		norm := math.Sqrt(sumSq)
		if norm > 1e-15 {
			for j := 0; j < k; j++ {
				val := D.At(i, j)
				D.Set(i, j, val/norm)
			}
		}
	}

	return &LSAModel{
		Vocabulary: vocabMap,
		IDFVector:  idfVec,
		U:          U,
		D:          D,
	}, nil
}

func SaveLSAModel(path string, model *LSAModel) error {
	jsonable := JsonableLSAModel{
		Vocabulary: model.Vocabulary,
		IDFVector:  model.IDFVector,
		U:          ConvertDenseTo2D(model.U),
		D:          ConvertDenseTo2D(model.D),
	}

	hasil, _ := json.Marshal(&jsonable)
	os.WriteFile(path, hasil, 0755)
	return nil
}

func LoadLSAModel(path string) (*LSAModel, error) {
	file, _ := os.ReadFile(path)

	var model JsonableLSAModel
	err := json.Unmarshal(file, &model)
	if err != nil {
		return nil, err
	}

	return &LSAModel{
		Vocabulary: model.Vocabulary,
		IDFVector:  model.IDFVector,
		U:          Convert2DtoDense(model.U),
		D:          Convert2DtoDense((model.D)),
	}, nil
}

// SearchDocuments mencari dokumen berdasarkan query teks.
// Dipanggil untuk Fitur Pencarian Teks & Rekomendasi.
func (model *LSAModel) SearchDocuments(query string, topK int) []DocResult {
	queryTokens := PreprocessText(query)

	m, _ := model.U.Dims()
	qVec := mat.NewDense(m, 1, nil)

	// Hitung TF dalam Query
	tfMap := make(map[int]float64)
	totalValidWords := 0.0

	for _, token := range queryTokens {
		if idx, exists := model.Vocabulary[token]; exists {
			tfMap[idx]++
			totalValidWords++
		}
	}

	// Hitung bobot TF-IDF untuk vektor Query
	if totalValidWords > 0 {
		for idx, count := range tfMap {
			tf := count / totalValidWords
			idf := model.IDFVector[idx]

			qVec.Set(idx, 0, tf*idf)
		}
	}
	// Normalisasi query
	_, k := model.U.Dims()
	q := mat.NewDense(1, k, nil)
	q.Mul(qVec.T(), model.U)

	qNorm := 0.0
	for j := 0; j < k; j++ {
		val := q.At(0, j)
		qNorm += val * val
	}
	qNorm = math.Sqrt(qNorm)

	if qNorm > 1e-15 {
		for j := 0; j < k; j++ {
			val := q.At(0, j)
			q.Set(0, j, val/qNorm)
		}
	} else {
		return []DocResult{}
	}

	// Hitung Cosine Similarity dengan Semua Dokumen
	// Sim(q, d_i) = q . d_i

	nDocs, _ := model.D.Dims()
	results := make([]DocResult, nDocs)

	for i := 0; i < nDocs; i++ {
		dotProduct := 0.0
		for j := 0; j < k; j++ {
			dotProduct += q.At(0, j) * model.D.At(i, j)
		}

		results[i] = DocResult{
			Index:      i,
			Similarity: dotProduct,
		}
	}

	// sort descending
	sort.Slice(results, func(i, j int) bool {
		return results[i].Similarity > results[j].Similarity
	})

	if topK > len(results) {
		topK = len(results)
	}

	return results[:topK]
}

func BuildTermDocumentMatrix(docs []string) (*mat.Dense, map[string]int) {
	// ngumpulin vocab
	uniqueWordsMap := make(map[string]bool)
	processedDocs := make([][]string, len(docs))

	for i, doc := range docs {
		tokens := PreprocessText(doc)
		processedDocs[i] = tokens

		for _, token := range tokens {
			uniqueWordsMap[token] = true
		}
	}

	// sort agar urutan baris matriks konsisten (A-Z).
	var vocabList []string
	for word := range uniqueWordsMap {
		vocabList = append(vocabList, word)
	}
	sort.Strings(vocabList)

	// mapping (kata -> index)
	vocabMap := make(map[string]int)
	for i, word := range vocabList {
		vocabMap[word] = i
	}

	// menghitung frekuensi kemunculan kata
	m := len(vocabList)
	n := len(docs)

	matrix := mat.NewDense(m, n, nil)

	for j, tokens := range processedDocs {
		for _, token := range tokens {
			rowIdx := vocabMap[token]

			currentVal := matrix.At(rowIdx, j)
			matrix.Set(rowIdx, j, currentVal+1)
		}
	}

	return matrix, vocabMap
}

func ComputeTFIDF(rawMatrix *mat.Dense) (*mat.Dense, []float64) {
	m, n := rawMatrix.Dims() // m = Terms (Baris), n = Docs (Kolom)

	// Hitung TF (Term-Frequency)

	tfMatrix := mat.NewDense(m, n, nil)

	for j := 0; j < n; j++ {
		colSum := 0.0
		for i := 0; i < m; i++ {
			colSum += rawMatrix.At(i, j)
		}

		if colSum > 0 {
			for i := 0; i < m; i++ {
				rawVal := rawMatrix.At(i, j)
				tfMatrix.Set(i, j, rawVal/colSum)
			}
		}
	}

	// Hitung IDF (Inverse Document Frequency)

	idfVector := make([]float64, m)

	for i := 0; i < m; i++ {
		df := 0.0
		for j := 0; j < n; j++ {
			if rawMatrix.At(i, j) > 0 {
				df++
			}
		}

		idfVal := math.Log10(float64(n) / (1.0 + df))
		idfVector[i] = idfVal
	}

	// Hitung TF-IDF

	tfidfMatrix := mat.NewDense(m, n, nil)

	for i := 0; i < m; i++ { // Loop Baris (Term)
		idf := idfVector[i]
		for j := 0; j < n; j++ { // Loop Kolom (Doc)
			tf := tfMatrix.At(i, j)
			// Kalikan TF * IDF
			tfidfMatrix.Set(i, j, tf*idf)
		}
	}

	return tfidfMatrix, idfVector
}
