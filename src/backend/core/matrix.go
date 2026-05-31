package core
import(
	"gonum.org/v1/gonum/mat"
)

func Convert2DtoDense(data [][]float64) *mat.Dense {
	if len(data) == 0 {
		return mat.NewDense(0, 0, nil)
	}

	rows := len(data)
	cols := len(data[0])
	flattened := make([]float64, rows*cols)
	for i, row := range data {
		for j, val := range row {
			flattened[i*cols+j] = val
		}
	}
	denseMatrix := mat.NewDense(rows, cols, flattened)
	return denseMatrix
}

func ConvertDenseTo2D(m *mat.Dense) [][]float64 {
	rows, cols := m.Dims()
	data2D := make([][]float64, rows)

	for i := 0; i < rows; i++ {
		data2D[i] = make([]float64, cols)
		for j := 0; j < cols; j++ {
			data2D[i][j] = m.At(i, j)
		}
	}
	return data2D
}