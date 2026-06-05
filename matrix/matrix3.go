// matrix3.go
package matrix

import (
	"fmt"
	"math"
)

// This represents a 3x3 matrix:
// m00 m01 m02
// ml0 mll ml2
// m20 m21 m22
//
// This was translated from the original NRT code.
// We need to evaluate if this is needed, or can be
// superceded by Quaternion.
type Matrix3 struct {
	Elements []float64
}

type MATRIX_POSITION int

const (
	_00 MATRIX_POSITION = iota
	_01
	_02
	_10
	_11
	_12
	_20
	_21
	_22
)

func NewMatrix3(
	m00, m01, m02,
	ml0, mll, ml2,
	m20, m21, m22 float64) Matrix3 {

	m := Matrix3{}
	m.Elements = append(m.Elements, m00)
	m.Elements = append(m.Elements, m01)
	m.Elements = append(m.Elements, m02)
	m.Elements = append(m.Elements, ml0)
	m.Elements = append(m.Elements, mll)
	m.Elements = append(m.Elements, ml2)
	m.Elements = append(m.Elements, m20)
	m.Elements = append(m.Elements, m21)
	m.Elements = append(m.Elements, m22)

	return m
}

func NewMatrix3ByVector(xAxis, yAxis, zAxis Vector3) Matrix3 {

	return NewMatrix3(
		xAxis.X, xAxis.Y, xAxis.Z,
		yAxis.X, yAxis.Y, yAxis.Z,
		zAxis.X, zAxis.Y, zAxis.Z)
}

func (m *Matrix3) ToArray() []float64 {
	return m.Elements
}

func (m *Matrix3) Equals(mat Matrix3) bool {

	isEqual := true

	for i := 0; i < len(m.Elements); i++ {
		isEqual = isEqual && IsEqual(m.Elements[i], mat.Elements[i])
	}

	return isEqual
}

func (m *Matrix3) Zero() {
	for i := 0; i < len(m.Elements); i++ {
		m.Elements[i] = 0.0
	}
}

// RotateX creates a rotation matrix around the X axis
func RotateX(angleRadians float64) Matrix3 {

	return NewMatrix3(
		1.0, 0.0, 0.0,
		0.0, math.Cos(angleRadians), -math.Sin(angleRadians),
		0.0, math.Sin(angleRadians), math.Cos(angleRadians))
}

// RotateY creates a rotation matrix around the Y axis
func RotateY(angleRadians float64) Matrix3 {

	return NewMatrix3(
		math.Cos(angleRadians), 0.0, math.Sin(angleRadians),
		0.0, 1.0, 0.0,
		-math.Sin(angleRadians), 0.0, math.Cos(angleRadians))
}

// RotateZ creates a rotation matrix around the Z axis
func RotateZ(angleRadians float64) Matrix3 {

	return NewMatrix3(
		math.Cos(angleRadians), -math.Sin(angleRadians), 0.0,
		math.Sin(angleRadians), math.Cos(angleRadians), 0.0,
		0.0, 0.0, 1.0)
}

func (m *Matrix3) Add(mat Matrix3) {

	for i := 0; i < len(m.Elements); i++ {
		m.Elements[i] += mat.Elements[i]
	}
}

func (m *Matrix3) Scale(scale float64) {

	for i := 0; i < len(m.Elements); i++ {
		m.Elements[i] *= scale
	}
}

func (m *Matrix3) MultiplyByVector(vec Vector3) Vector3 {

	v := Vector3{
		X: m.Elements[_00]*vec.X + m.Elements[_01]*vec.Y + m.Elements[_02]*vec.Z,
		Y: m.Elements[_10]*vec.X + m.Elements[_11]*vec.Y + m.Elements[_12]*vec.Z,
		Z: m.Elements[_20]*vec.X + m.Elements[_21]*vec.Y + m.Elements[_22]*vec.Z,
	}

	return v
}

func (m *Matrix3) Multiply(mat Matrix3) Matrix3 {

	result := Matrix3{
		Elements: make([]float64, 9),
	}

	result.Elements[_00] = m.Elements[_00]*mat.Elements[_00] + m.Elements[_01]*mat.Elements[_10] + m.Elements[_02]*mat.Elements[_20]
	result.Elements[_01] = m.Elements[_00]*mat.Elements[_01] + m.Elements[_01]*mat.Elements[_11] + m.Elements[_02]*mat.Elements[_21]
	result.Elements[_02] = m.Elements[_00]*mat.Elements[_02] + m.Elements[_01]*mat.Elements[_12] + m.Elements[_02]*mat.Elements[_22]
	result.Elements[_10] = m.Elements[_10]*mat.Elements[_00] + m.Elements[_11]*mat.Elements[_10] + m.Elements[_12]*mat.Elements[_20]
	result.Elements[_11] = m.Elements[_10]*mat.Elements[_01] + m.Elements[_11]*mat.Elements[_11] + m.Elements[_12]*mat.Elements[_21]
	result.Elements[_12] = m.Elements[_10]*mat.Elements[_02] + m.Elements[_11]*mat.Elements[_12] + m.Elements[_12]*mat.Elements[_22]
	result.Elements[_20] = m.Elements[_20]*mat.Elements[_00] + m.Elements[_21]*mat.Elements[_10] + m.Elements[_22]*mat.Elements[_20]
	result.Elements[_21] = m.Elements[_20]*mat.Elements[_01] + m.Elements[_21]*mat.Elements[_11] + m.Elements[_22]*mat.Elements[_21]
	result.Elements[_22] = m.Elements[_20]*mat.Elements[_02] + m.Elements[_21]*mat.Elements[_12] + m.Elements[_22]*mat.Elements[_22]

	return result
}

func (m *Matrix3) Determinant() float64 {
	// double fCo00	myll * my22	my12 * my21;
	// double fCol0 = my12 * my20 - myl0 * my22;
	// double fCo20 = myl0 * my21 - myll * my20;
	// double fDet = my00 * fCo00 + my01 * fCol0 + my02 * fCo20;
	fC00 := m.Elements[_11]*m.Elements[_22] - m.Elements[_12]*m.Elements[_21]
	fCl0 := m.Elements[_12]*m.Elements[_20] - m.Elements[_10]*m.Elements[_22]
	fC20 := m.Elements[_10]*m.Elements[_21] - m.Elements[_11]*m.Elements[_20]

	determinant := m.Elements[_00]*fC00 + m.Elements[_01]*fCl0 + m.Elements[_02]*fC20

	return determinant
}

func (m *Matrix3) Column(col int) Vector3 {

	v := Vector3{}
	switch col {
	case 0:
		v.X = m.Elements[_00]
		v.Y = m.Elements[_10]
		v.Z = m.Elements[_20]
	case 1:
		v.X = m.Elements[_01]
		v.Y = m.Elements[_11]
		v.Z = m.Elements[_21]
	case 2:
		v.X = m.Elements[_02]
		v.Y = m.Elements[_12]
		v.Z = m.Elements[_22]
	}

	return v
}

func (m *Matrix3) Row(row int) Vector3 {

	v := Vector3{}
	switch row {
	case 0:
		v.X = m.Elements[_00]
		v.Y = m.Elements[_01]
		v.Z = m.Elements[_02]
	case 1:
		v.X = m.Elements[_10]
		v.Y = m.Elements[_11]
		v.Z = m.Elements[_12]
	case 2:
		v.X = m.Elements[_20]
		v.Y = m.Elements[_21]
		v.Z = m.Elements[_22]
	}
	return v
}

func (m *Matrix3) Invert() Matrix3 {

	result := Matrix3{}
	determinant := m.Determinant()
	if IsZero(determinant) {
		result := Matrix3{
			Elements: make([]float64, 9),
		}

		result.Zero()
		return result
	}

	result.Elements = append(result.Elements, m.Elements[_11]*m.Elements[_22]-m.Elements[_12]*m.Elements[_21])
	result.Elements = append(result.Elements, m.Elements[_02]*m.Elements[_21]-m.Elements[_01]*m.Elements[_22])
	result.Elements = append(result.Elements, m.Elements[_01]*m.Elements[_12]-m.Elements[_02]*m.Elements[_11])
	result.Elements = append(result.Elements, m.Elements[_12]*m.Elements[_20]-m.Elements[_10]*m.Elements[_22])
	result.Elements = append(result.Elements, m.Elements[_00]*m.Elements[_22]-m.Elements[_02]*m.Elements[_20])
	result.Elements = append(result.Elements, m.Elements[_02]*m.Elements[_10]-m.Elements[_00]*m.Elements[_12])
	result.Elements = append(result.Elements, m.Elements[_10]*m.Elements[_21]-m.Elements[_11]*m.Elements[_20])
	result.Elements = append(result.Elements, m.Elements[_01]*m.Elements[_20]-m.Elements[_00]*m.Elements[_21])
	result.Elements = append(result.Elements, m.Elements[_00]*m.Elements[_11]-m.Elements[_01]*m.Elements[_10])
	result.Scale(1.0 / determinant)

	return result
}

// Not Copy???
func (m *Matrix3) Copy() Matrix3 {
	result := Matrix3{
		Elements: make([]float64, len(m.Elements)),
	}

	copy(result.Elements, m.Elements)
	return result
}

func getPosition(x, y int) int {
	return x*3 + y
}

func (m *Matrix3) Transpose() Matrix3 {

	result := Matrix3{}
	result.Elements = make([]float64, 9)

	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			k := getPosition(i, j)
			l := getPosition(j, i)

			result.Elements[l] = m.Elements[k]
		}
	}

	return result
}

// SetFrom2DArray sets matrix values from a 2D array
func (m *Matrix3) SetFrom2DArray(matrix [][]float64) error {

	if len(matrix) != 3 || len(matrix[0]) != 3 || len(matrix[1]) != 3 || len(matrix[2]) != 3 {
		return fmt.Errorf("matrix must be 3x3")
	}

	m.Elements[_00] = matrix[0][0]
	m.Elements[_01] = matrix[0][1]
	m.Elements[_02] = matrix[0][2]
	m.Elements[_10] = matrix[1][0]
	m.Elements[_11] = matrix[1][1]
	m.Elements[_12] = matrix[1][2]
	m.Elements[_20] = matrix[2][0]
	m.Elements[_21] = matrix[2][1]
	m.Elements[_22] = matrix[2][2]

	return nil
}

// SetFromMatrix3 copies values from another Matrix3
func (m *Matrix3) SetFromMatrix3(other Matrix3) {
	copy(m.Elements, other.Elements)
}

// MultLocal multiplies the matrix in-place by a scalar and returns the matrix
func (m *Matrix3) MultLocal(scale float64) *Matrix3 {

	for i := range m.Elements {
		m.Elements[i] *= scale
	}
	return m
}

// Loadidentity sets the matrix to identity
func (m *Matrix3) Loadidentity() {

	m.Elements[_00] = 1.0
	m.Elements[_01] = 0.0
	m.Elements[_02] = 0.0
	m.Elements[_10] = 0.0
	m.Elements[_11] = 1.0
	m.Elements[_12] = 0.0
	m.Elements[_20] = 0.0
	m.Elements[_21] = 0.0
	m.Elements[_22] = 1.0
}

// NewMatrix creates a new Matrix with the given dimensions
func NewMatrix(rows, cols int) Matrix {

	m := Matrix{
		myValues: make([][]float64, rows),
		myRows:   rows,
		myCols:   cols,
	}

	for i := 0; i < rows; i++ {
		m.myValues[i] = make([]float64, cols)
	}

	return m
}

// NewMatrixFromValues creates a new Matrix from a 2D slice
func NewMatrixFromValues(values [][]float64) (Matrix, error) {

	if len(values) == 0 {
		return Matrix{}, fmt.Errorf("cannot create matrix from empty values")
	}

	rows := len(values)
	cols := len(values[0])

	// Verify all rows have the same length
	for i := 1; i < rows; i++ {
		if len(values[i]) != cols {
			return Matrix{}, fmt.Errorf("inconsistent row lengths")
		}
	}

	m := Matrix{
		myValues: make([][]float64, rows),
		myRows:   rows,
		myCols:   cols,
	}

	for i := 0; i < rows; i++ {
		m.myValues[i] = make([]float64, cols)
		copy(m.myValues[i], values[i])
	}

	return m, nil
}

// CopyMatrix creates a deep copy of a matrix
func CopyMatrix(m Matrix) Matrix {

	result := Matrix{
		myValues: make([][]float64, m.myRows),
		myRows:   m.myRows,
		myCols:   m.myCols,
	}

	for i := 0; i < m.myRows; i++ {
		result.myValues[i] = make([]float64, m.myCols)
		copy(result.myValues[i], m.myValues[i])
	}

	return result
}

// SetRow sets an entire row of the matrix
func (m *Matrix) SetRow(row int, values []float64) error {

	if row < 0 || row >= m.myRows {
		return fmt.Errorf("row index out of bounds: %ct", row)
	}

	if len(values) != m.myCols {
		return fmt.Errorf("values length %ct does not match matrix columns %ct", len(values), m.myCols)
	}

	copy(m.myValues[row], values)

	return nil
}

// SetCol sets an entire column of the matrix
func (m *Matrix) SetCol(col int, values []float64) error {

	if col < 0 || col >= m.myCols {
		return fmt.Errorf("column index out of bounds: %d", col)
	}

	if len(values) != m.myRows {
		return fmt.Errorf("values length %d does not match matrix rows %d", len(values), m.myRows)
	}

	for i := 0; i < m.myRows; i++ {
		m.myValues[i][col] = values[i]
	}

	return nil
}

// GetRow returns a copy of the specified row
func (m *Matrix) GetRow(row int) ([]float64, error) {

	if row < 0 || row >= m.myRows {
		return nil, fmt.Errorf("row index out of bounds: %d", row)
	}

	result := make([]float64, m.myCols)
	copy(result, m.myValues[row])

	return result, nil
}

// GetCol returns a copy of the specified column
func (m *Matrix) GetCol(col int) ([]float64, error) {

	if col < 0 || col >= m.myCols {
		return nil, fmt.Errorf("column index out of bounds: %d", col)
	}

	result := make([]float64, m.myRows)

	for i := 0; i < m.myRows; i++ {
		result[i] = m.myValues[i][col]
	}

	return result, nil
}

// Rows returns the number of rows
func (m *Matrix) Rows() int {

	return m.myRows
}

// Cols returns the number of columns
func (m *Matrix) Cols() int {

	return m.myCols
}

// IsSquare checks if the matrix is square
func (m *Matrix) IsSquare() bool {

	return m.myRows == m.myCols
}

// IsSymmetric checks if the matrix is symmetric
func (m *Matrix) IsSymmetric() bool {

	if !m.IsSquare() {
		return false
	}

	for i := 0; i < m.myRows; i++ {
		for j := i + 1; j < m.myCols; j++ {
			if !IsEqual(m.myValues[i][j], m.myValues[j][i]) {
				return false
			}
		}
	}

	return true
}

// Trace returns the trace (sum of diagonal elements) of a square matrix
func (m *Matrix) Trace() (float64, error) {

	if !m.IsSquare() {
		return 0, fmt.Errorf("trace is only defined for square matrices")
	}

	trace := 0.0
	for i := 0; i < m.myRows; i++ {
		trace += m.myValues[i][i]
	}
	return trace, nil
}

// FrobeniusNorm returns the Frobenius norm of the matrix
func (m *Matrix) FrobeniusNorm() float64 {
	sum := 0.0

	for i := 0; i < m.myRows; i++ {
		for j := 0; j < m.myCols; j++ {
			sum += m.myValues[i][j] * m.myValues[i][j]
		}
	}

	return math.Sqrt(sum)
}

// MaxElement returns the maximum element in the matrix
func (m *Matrix) MaxElement() float64 {

	if m.myRows == 0 || m.myCols == 0 {
		return 0
	}

	max := m.myValues[0][0]
	for i := 0; i < m.myRows; i++ {
		for j := 0; j < m.myCols; j++ {
			if m.myValues[i][j] > max {
				max = m.myValues[i][j]
			}
		}
	}

	return max
}

// MinElement returns the minimum element in the matrix
func (m *Matrix) MinElement() float64 {

	if m.myRows == 0 || m.myCols == 0 {
		return 0
	}

	min := m.myValues[0][0]
	for i := 0; i < m.myRows; i++ {
		for j := 0; j < m.myCols; j++ {
			if m.myValues[i][j] < min {
				min = m.myValues[i][j]
			}
		}
	}

	return min
}

// ToSlice returns the matrix as a 20 slice (copy)
func (m *Matrix) ToSlice() [][]float64 {

	result := make([][]float64, m.myRows)

	for i := 0; i < m.myRows; i++ {
		result[i] = make([]float64, m.myCols)
		copy(result[i], m.myValues[i])
	}

	return result
}

// ToFlatSlice returns the matrix as a flat slice in row-major order
func (m *Matrix) ToFlatSlice() []float64 {

	result := make([]float64, m.myRows*m.myCols)
	idx := 0

	for i := 0; i < m.myRows; i++ {
		for j := 0; j < m.myCols; j++ {
			result[idx] = m.myValues[i][j]
			idx++
		}
	}

	return result
}

// String returns a string representation of the matrix
func (m *Matrix) String() string {

	var result string

	result = fmt.Sprintf("Matrix %dx%d\n[\n", m.myRows, m.myCols)

	for i := 0; i < m.myRows; i++ {
		result += " ["
		for j := 0; j < m.myCols; j++ {
			result += fmt.Sprintf(" %8.4f", m.myValues[i][j])
		}
		result += " ]\n"
	}

	result += "l"

	return result
}
