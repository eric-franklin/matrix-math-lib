// matrix.go
package matrix

import (
	"fmt"
)

type Matrix struct {
	myValues [][]float64
	myRows   int
	myCols   int
}

func (m *Matrix) Identity(rows int) Matrix {

	identityMatrix := Matrix{
		myValues: make([][]float64, rows),
		myRows:   rows,
		myCols:   rows,
	}
	// Initialize each row
	for i := 0; i < rows; i++ {
		identityMatrix.myValues[i] = make([]float64, rows)
		// Set diagonal element to 1
		identityMatrix.myValues[i][i] = 1.0
	}

	return identityMatrix
}

func (m *Matrix) GetAt(row int, col int) float64 {

	if m.myValues == nil {
		return 0
	} else {
		return m.myValues[row][col]
	}
}

func (m *Matrix) PutAt(row int, col int, v float64) {
	m.myValues[row][col] = v
}

func (m *Matrix) PutAtReflexive(row int, col int, v float64) {
	m.myValues[row][col] = v
	if m.myRows > col && m.myCols > row {
		m.myValues[col][row] = v
	}
}

func (m *Matrix) PutAtCol(col int, v Vector3) {
	m.myValues[0][col] = v.X
	m.myValues[1][col] = v.Y
	m.myValues[2][col] = v.Z
}

func (m *Matrix) PutAtRow(row int, v Vector3) {
	m.myValues[row][0] = v.X
	m.myValues[row][1] = v.Y
	m.myValues[row][2] = v.Z
}

func (m *Matrix) Add(mat Matrix) Matrix {
	// Check if matrices have compatible dimensions
	if mat.myRows != m.myRows || mat.myCols != m.myCols {
		fmt.Println("Matrices have different sizes")
		return Matrix{}
	}

	result := Matrix{
		myValues: make([][]float64, m.myRows),
		myRows:   m.myRows,
		myCols:   m.myCols,
	}

	// Initialize each row of the result matrix
	for i := 0; i < m.myRows; i++ {
		result.myValues[i] = make([]float64, m.myCols)
	}

	// Perform additionX
	for i := 0; i < m.myRows; i++ {
		for j := 0; j < m.myCols; j++ {
			result.myValues[i][j] = m.myValues[i][j] + mat.myValues[i][j]
		}
	}

	return result
}

func (m *Matrix) AddConstant(f float64) Matrix {

	result := Matrix{
		myValues: make([][]float64, m.myRows),
		myRows:   m.myRows,
		myCols:   m.myCols,
	}

	// Initialize each row of the result matrix
	for i := 0; i < m.myRows; i++ {
		result.myValues[i] = make([]float64, m.myCols)
		// Add constant to each element
		for j := 0; j < m.myCols; j++ {
			result.myValues[i][j] = m.myValues[i][j] + f
		}
	}

	return result
}

func (m *Matrix) Subtract(mat Matrix) Matrix {

	if mat.myRows != m.myRows || mat.myCols != m.myCols {
		fmt.Println("Matrices have different sizes")
		return Matrix{}
	}

	result := Matrix{
		myValues: make([][]float64, m.myRows),
		myRows:   m.myRows,
		myCols:   m.myCols,
	}

	// Initialize each row of the result matrix
	for i := 0; i < m.myRows; i++ {
		result.myValues[i] = make([]float64, m.myCols)
		for j := 0; j < m.myCols; j++ {
			result.myValues[i][j] = m.myValues[i][j] - mat.myValues[i][j]
		}
	}

	return result
}

func (m *Matrix) SubtractConstant(f float64) Matrix {

	result := Matrix{
		myValues: make([][]float64, m.myRows),
		myRows:   m.myRows,
		myCols:   m.myCols,
	}

	// Initialize each row of the result matrix
	for i := 0; i < m.myRows; i++ {
		result.myValues[i] = make([]float64, m.myCols)
		for j := 0; j < m.myCols; j++ {
			result.myValues[i][j] = m.myValues[i][j] - f
		}
	}

	return result
}

func (m *Matrix) Multiply(matrix Matrix) Matrix {

	if m.myCols != matrix.myRows {
		fmt.Println("To multiply the matrices, the columns of the first matrix must equal the rows of the second matrix")
		return Matrix{}
	}

	result := Matrix{
		myValues: make([][]float64, m.myRows),
		myRows:   m.myRows,
		myCols:   matrix.myCols,
	}

	// Initialize each row of the result matrix
	for i := 0; i < result.myRows; i++ {
		result.myValues[i] = make([]float64, result.myCols)
	}

	for i := 0; i < m.myRows; i++ {
		for j := 0; j < matrix.myCols; j++ {
			sum := 0.0
			for k := 0; k < m.myCols; k++ {
				sum += m.myValues[i][k] * matrix.myValues[k][j]
			}
			result.myValues[i][j] = sum
		}
	}

	return result
}

func (m *Matrix) MultiplyVect(v Vector3) Vector3 {

	if m.myCols != 3 {
		fmt.Println("Can't do this!")
		return Vector3{}
	}

	var result Vector3
	var row int = 0

	for row < m.myRows {
		tmp := 0.0
		var col int = 0

		for col < m.myCols {
			tmp = tmp + m.myValues[row][col]*Get(v, col)
			col++
		}

		if row == 0 {
			result.X = tmp
		} else if row == 1 {
			result.Y = tmp
		} else if row == 2 {
			result.Z = tmp
		}
		row++
	}

	return result
}

func (m *Matrix) MultiplyConstant(f float64) Matrix {

	result := Matrix{
		myValues: make([][]float64, m.myRows),
		myRows:   m.myRows,
		myCols:   m.myCols,
	}

	for i := 0; i < m.myRows; i++ {
		result.myValues[i] = make([]float64, m.myCols)
		for j := 0; j < m.myCols; j++ {
			result.myValues[i][j] = m.myValues[i][j] * f
		}
	}

	return result
}

func (m *Matrix) DivideConstant(f float64) Matrix {

	if IsZero(f) {
		fmt.Println("Division by zero")
		return Matrix{}
	}

	result := Matrix{
		myValues: make([][]float64, m.myRows),
		myRows:   m.myRows,
		myCols:   m.myCols,
	}

	for i := 0; i < m.myRows; i++ {
		result.myValues[i] = make([]float64, m.myCols)
		for j := 0; j < m.myCols; j++ {
			result.myValues[i][j] = m.myValues[i][j] / f
		}
	}

	return result
}

func (m *Matrix) InvComatrix(row int, col int) Matrix {

	// Check for negative indices and out of bounds
	if row < 0 || col < 0 || row >= m.myRows || col >= m.myCols {
		fmt.Println("Invalid indices for submatrix")
		return Matrix{}
	}

	result := Matrix{
		myValues: make([][]float64, m.myRows-1),
		myRows:   m.myRows - 1,
		myCols:   m.myCols - 1,
	}

	for i := 0; i < result.myRows; i++ {
		result.myValues[i] = make([]float64, result.myCols)
	}

	for i := 0; i < m.myRows-1; i++ {
		for j := 0; j < m.myCols-1; j++ {
			sourceI := i
			sourceJ := j
			if i >= row {
				sourceI = i + 1
			}
			if j >= col {
				sourceJ = j + 1
			}

			result.myValues[i][j] = m.myValues[sourceI][sourceJ]
		}
	}

	return result
}

func (m *Matrix) Transpose() Matrix {

	result := Matrix{
		myValues: make([][]float64, m.myCols),
		myRows:   m.myCols,
		myCols:   m.myRows,
	}

	for i := 0; i < result.myRows; i++ {
		result.myValues[i] = make([]float64, result.myCols)
	}

	for i := 0; i < m.myRows; i++ {
		for j := 0; j < m.myCols; j++ {
			result.myValues[j][i] = m.myValues[i][j]
		}
	}

	return result
}

func (m *Matrix) Invert() Matrix {

	if m.myRows != m.myCols {
		fmt.Println("Cannot invert non-square matrix")
		return Matrix{}
	}

	n := m.myCols

	// Special case for lxl matrix
	if n == 1 {
		if IsEqual(m.myValues[0][0], 0) {
			fmt.Println("Matrix is not invertible")
			return Matrix{}
		}

		return Matrix{
			myValues: [][]float64{{1.0 / m.myValues[0][0]}},
			myRows:   1,
			myCols:   1,
		}
	}

	cofactorMatrix := Matrix{
		myValues: make([][]float64, n),
		myRows:   n,
		myCols:   n,
	}

	// Initialize cofactor matrix rows
	for i := 0; i < n; i++ {
		cofactorMatrix.myValues[i] = make([]float64, n)
		for j := 0; j < n; j++ {
			cofactorMatrix.myValues[i][j] = m.cofactor(i, j)
		}
	}

	// Calculate determinant using first row
	det := 0.0
	for i := 0; i < n; i++ {
		det += m.myValues[0][i] * cofactorMatrix.myValues[0][i]
	}
	if IsEqual(det, 0) {
		fmt.Println("Matrix is not invertible")
		return Matrix{}
	}

	// Create result matrix
	result := Matrix{
		myValues: make([][]float64, n),
		myRows:   n,
		myCols:   n,
	}

	// Initialize result matrix rows
	for i := 0; i < n; i++ {
		result.myValues[i] = make([]float64, n)
	}

	// Calculate inverse using adjugate (transpose of cofactor) divided by determinant
	for i := 0; i < n; i++ {
		for j := 0; j < n; j++ {
			result.myValues[i][j] = cofactorMatrix.myValues[j][i] / det
		}
	}

	return result
}

// Helper method to calculate cofactor
func (m *Matrix) cofactor(row, col int) float64 {
	minor := m.InvComatrix(row, col)
	sign := 1.0
	if (row+col)%2 != 0 {
		sign = -1.0
	}

	return sign * minor.determinant()
}

func (m *Matrix) determinant() float64 {
	// Check if matrix is square
	if m.myRows != m.myCols {
		fmt.Println("Cannot calculate determinant of non-square matrix")
		return 0.0
	}

	n := m.myCols
	// Base case: 1x1 matrix
	if n == 1 {
		return m.myValues[0][0]
	}

	// Special case: 2x2 matrix
	if n == 2 {
		return (m.myValues[0][0] * m.myValues[1][1]) - (m.myValues[1][0] * m.myValues[0][1])
	}

	// For larger matrices, use cofactor expansion along first row
	det := 0.0
	for i := 0; i < n; i++ {
		cofactorValue := m.cofactor(0, i)
		det += m.myValues[0][i] * cofactorValue
	}

	return det
}
