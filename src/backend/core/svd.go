package core

import (
	"math"
	"math/rand"

	"gonum.org/v1/gonum/mat"
)

// mencari eigenvalue terbesar dan eigenvectornya dengan power iteration
func FindLargestEigen(A *mat.Dense) (float64, *mat.Dense) {
	r, _ := A.Dims()

	// random vector b
	bData := make([]float64, r)
	for i := range bData {
		bData[i] = rand.Float64()
	}
	b := mat.NewDense(r, 1, bData)

	// Normalisasi awal
	norm := Norm(b)
	b.Scale(1/norm, b)

	var eigenvalue float64
	var bNext mat.Dense

	tolerance := 1e-9

	for i := 0; i < 1000; i++ {
		bNext.Mul(A, b)

		eigenvalue = Norm(&bNext)

		if eigenvalue < 1e-15 {
			break
		}

		bNext.Scale(1/eigenvalue, &bNext)

		var diff mat.Dense
		diff.Sub(&bNext, b)
		errVal := Norm(&diff)

		b.CloneFrom(&bNext)

		if errVal < tolerance {
			break
		}
	}

	return eigenvalue, b
}

func ComputeUinSVD(A *mat.Dense, k int) *mat.Dense {
	d, n := A.Dims()

	// Validasi k
	if k > n {
		k = n
	}
	if k > d {
		k = d
	}
	// M = A_transpose * A
	M := mat.NewDense(n, n, nil)
	M.Mul(A.T(), A)

	V := mat.NewDense(n, k, nil)
	sigma := make([]float64, k)

	M_copy := mat.NewDense(n, n, nil)
	M_copy.CloneFrom(M)

	// loop mencari top k
	for i := 0; i < k; i++ {
		lambda, eigenv := FindLargestEigen(M_copy)

		// nilai singular
		singular := math.Sqrt(lambda)
		sigma[i] = singular

		for row := 0; row < n; row++ {
			V.Set(row, i, eigenv.At(row, 0))
		}

		// M_new = M_old - lambda * (v * v^T)
		var vvT mat.Dense
		vvT.Mul(eigenv, eigenv.T())
		vvT.Scale(lambda, &vvT)
		M_copy.Sub(M_copy, &vvT)
	}

	// U = A * V * Sigma^-1
	U := mat.NewDense(d, k, nil)
	U.Mul(A, V)

	// normalisasi, setiap elemen u dikali dengan 1/singular
	for i := 0; i < k; i++ {
		singular := sigma[i]
		if singular > 1e-15 {
			for row := 0; row < d; row++ {
				val := U.At(row, i)
				U.Set(row, i, val/singular)
			}
		} else {
			for row := 0; row < d; row++ {
				U.Set(row, i, 0)
			}
		}
	}

	return U
}

func Norm(v *mat.Dense) float64 {
	r, _ := v.Dims()
	sumSq := 0.0
	for i := 0; i < r; i++ {
		val := v.At(i, 0)
		sumSq += val * val
	}
	return math.Sqrt(sumSq)
}
