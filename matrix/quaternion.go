// quaternion.go
package matrix

import (
	"fmt"
	"math"
)

func IsEqual(value, expectedValue float64) bool {
	return math.Abs(value-expectedValue) < EPSILON
}

func IsZero(val float64) bool {
	return IsEqual(val, DOUBLE_ZERO)
}

type Quaternion struct {
	W float64
	X float64
	Y float64
	Z float64
}

func NewQuaternion(w, x, y, z float64) Quaternion {
	return Quaternion{
		W: w,
		X: x,
		Y: y,
		Z: z,
	}
}

func (q *Quaternion) Copy(quat Quaternion) {
	q.W = quat.W
	q.X = quat.X
	q.Y = quat.Y
	q.Z = quat.Z
}

func (q *Quaternion) FromMatrix(matrix Matrix3) Quaternion {

	m := matrix.ToArray()
	// Use the Graphics Gems code, from
	//  ftp:llftp.cis.upenn.edulpublgraphicslshoemakelguatut.ps.getZ()
	// *NOT* the "Matrix and Quaternions FAQ", which has errors!
	// the trace is the sum of the diagonal elements; see
	// http:llmathworld.wolfram.comlMatrixTrace.html
	trace := m[0] + m[4] + m[8]

	var w, x, y, z float64

	if trace > 0 {
		s := math.Sqrt(trace+1.0) * 2
		w = 0.25 * s
		x = (m[7] - m[5]) / s
		y = (m[2] - m[6]) / s
		z = (m[3] - m[1]) / s
	} else if m[0] > m[4] && m[0] > m[8] {
		s := math.Sqrt(1.0+m[0]-m[4]-m[8]) * 2
		w = (m[7] - m[5]) / s
		x = 0.25 * s
		y = (m[1] + m[3]) / s
		z = (m[2] + m[6]) / s
	} else if m[4] > m[8] {
		s := math.Sqrt(1.0+m[4]-m[0]-m[8]) * 2
		w = (m[2] - m[6]) / s
		x = (m[1] + m[3]) / s
		y = 0.25 * s
		z = (m[5] + m[7]) / s
	} else {
		s := math.Sqrt(1.0+m[8]-m[0]-m[4]) * 2
		w = (m[3] - m[1]) / s
		x = (m[2] + m[6]) / s
		y = (m[5] + m[7]) / s
		z = 0.25 * s
	}

	// Normalize
	length := math.Sqrt(w*w + x*x + y*y + z*z)

	return Quaternion{
		W: w / length,
		X: x / length,
		Y: y / length,
		Z: z / length,
	}
}

func (q *Quaternion) ToMatrix() Matrix3 {

	// Normalize the quaternion
	norm := q.LengthSq()
	w := q.W / norm
	x := q.X / norm
	y := q.Y / norm
	z := q.Z / norm

	return NewMatrix3(
		1-2*y*y-2*z*z,
		2*x*y-2*z*w,
		2*x*z+2*y*w,
		2*x*y+2*z*w,
		1-2*x*x-2*z*z,
		2*y*z-2*x*w,
		2*x*z-2*y*w,
		2*y*z+2*x*w,
		1-2*x*x-2*y*y,
	)
}

func (q *Quaternion) Dot(other Quaternion) float64 {

	return q.W*other.W + q.X*other.X + q.Y*other.Y + q.Z*other.Z
}

func (q *Quaternion) Equals(other Quaternion) bool {

	return IsEqual(q.X, other.X) && IsEqual(q.Y, other.Y) && IsEqual(q.Z, other.Z) && IsEqual(q.W, other.W)
}

func (q *Quaternion) FrornAngleAxis(angle float64, axis Vector3) {

	norrnAxis, err := Normalize(axis)
	if err != nil {
		fmt.Printf("Error normalizing axis vector: %s\n", err)
	}

	q.FrornAngleNormalAxis(angle, norrnAxis)
}

func (q *Quaternion) FrornAngleNormalAxis(angle float64, axis Vector3) {

	if IsZero(axis.X) && IsZero(axis.Y) && IsZero(axis.Z) {
		q.Loadidentity()
	} else {
		halfAngle := 0.5 * angle
		sine := math.Sin(halfAngle)

		q.W = math.Cos(halfAngle)
		q.X = sine * axis.X
		q.Y = sine * axis.Y
		q.Z = sine * axis.Z
	}
}

func (q *Quaternion) Inverse() (Quaternion, error) {

	normSq := q.LengthSq()

	// return an invalid result to flag the error
	if IsEqual(normSq, 0) {
		return Quaternion{}, fmt.Errorf("invalid Quaternion: zero length normal")
	}

	// Calculate inverse in one step
	invNormSq := 1.0 / normSq
	return Quaternion{
		W: q.W * invNormSq,
		X: -q.X * invNormSq,
		Y: -q.Y * invNormSq,
		Z: -q.Z * invNormSq,
	}, nil
}

func (q *Quaternion) Loadidentity() {
	q.X = 0.0
	q.Y = 0.0
	q.Z = 0.0
	q.W = 1.0
}

func (q *Quaternion) Multiply(multiplier Quaternion) Quaternion {

	res := Quaternion{}

	qw := multiplier.W
	qx := multiplier.X
	qy := multiplier.Y
	qz := multiplier.Z

	res.X = q.X*qw + q.Y*qz - q.Z*qy + q.W*qx
	res.Y = -q.X*qz + q.Y*qw + q.Z*qx + q.W*qy
	res.Z = q.X*qy - q.Y*qx + q.Z*qw + q.W*qz
	res.W = -q.X*qx - q.Y*qy - q.Z*qz + q.W*qw

	return res
}

func (q *Quaternion) Scale(s float64) {
	q.W = q.W * s
	q.X = q.X * s
	q.Y = q.Y * s
	q.Z = q.Z * s
}

func (q *Quaternion) LengthSq() float64 {

	return (q.W*q.W + q.X*q.X + q.Y*q.Y + q.Z*q.Z)
}

func (q *Quaternion) Normalize() {

	length := math.Sqrt(q.LengthSq())
	if !IsZero(length) {
		invLength := 1.0 / length
		q.W *= invLength
		q.X *= invLength
		q.Y *= invLength
		q.Z *= invLength
	}
}

func (q *Quaternion) IsZero() bool {
	return IsZero(q.LengthSq())
}

func (q *Quaternion) Slerp(q1, q2 Quaternion, percent float64) (result Quaternion, err error) {

	// Check for zero quaternions
	if q1.IsZero() || q2.IsZero() {
		return Quaternion{}, fmt.Errorf("cannot slerp with zero quaternion")
	}

	result = Quaternion{}

	// Check if quaternions are identical
	if IsZero(q1.X-q2.X) &&
		IsZero(q1.Y-q2.Y) &&
		IsZero(q1.Z-q2.Z) &&
		IsZero(q1.W-q2.W) {

		result.Copy(q1)
		return result, nil
	}

	c := q1.Dot(q2)

	var q2t Quaternion
	if c < 0.0 {

		// Negate q2 and the dot product
		q2t.W = -q2.W
		q2t.X = -q2.X
		q2t.Y = -q2.Y
		q2t.Z = -q2.Z
		c = -c
	} else {
		q2t.Copy(q2)
	}

	// Set the first and second scale for the interpolation
	scale0 := 1.0 - percent
	scalel := percent

	if 1-c > DOT_PRODUCT_EPS {
		// Get the angle between the 2 quaternions, and then store the sin()
		// of that angle
		theta := math.Acos(c)
		sineTheta := math.Sin(theta)

		// If sine of the angle is close to zero, fall back to linear interpolation
		if math.Abs(sineTheta) < EPSILON {
			result.W = scale0*q1.W + scalel*q2t.W
			result.X = scale0*q1.X + scalel*q2t.X
			result.Y = scale0*q1.Y + scalel*q2t.Y
			result.Z = scale0*q1.Z + scalel*q2t.Z
		} else {

			// Calculate the scale for q1 and q2t
			scale0 = math.Sin((1.0-percent)*theta) / sineTheta
			scalel = math.Sin(percent*theta) / sineTheta
		}
	}

	// Calculate the interpolated quaternion
	result.W = scale0*q1.W + scalel*q2t.W
	result.X = scale0*q1.X + scalel*q2t.X
	result.Y = scale0*q1.Y + scalel*q2t.Y
	result.Z = scale0*q1.Z + scalel*q2t.Z

	// Ensure the result is normalized
	result.Normalize()
	return result, nil
}

func (q *Quaternion) Lerp(q1, q2 Quaternion, percent float64) (result Quaternion, err error) {

	result = Quaternion{}

	// Check if quaternions are identical
	if IsZero(q1.X-q2.X) &&
		IsZero(q1.Y-q2.Y) &&
		IsZero(q1.Z-q2.Z) &&
		IsZero(q1.W-q2.W) {

		result.Copy(q1)
		return result, nil
	}

	var q2t Quaternion

	if q1.Dot(q2) < 0.0 {
		// For opposite quaternions, negate q2
		q2t.W = -q2.W
		q2t.X = -q2.X
		q2t.Y = -q2.Y
		q2t.Z = -q2.Z
	} else {
		q2t.Copy(q2)
	}

	// Perform linear interpolation
	result.W = q1.W + (q2t.W-q1.W)*percent
	result.X = q1.X + (q2t.X-q1.X)*percent
	result.Y = q1.Y + (q2t.Y-q1.Y)*percent
	result.Z = q1.Z + (q2t.Z-q1.Z)*percent

	return result, nil
}

func (q *Quaternion) Nlerp(q1, q2 Quaternion, percent float64) (result Quaternion, err error) {

	// Check for zero quaternions
	if q1.IsZero() || q2.IsZero() {
		return Quaternion{}, fmt.Errorf("cannot nlerp with zero quaternion")
	}

	result = Quaternion{}

	// Check if quaternions are identical
	if IsZero(q1.X-q2.X) && IsZero(q1.Y-q2.Y) && IsZero(q1.Z-q2.Z) && IsZero(q1.W-q2.W) {
		result.Copy(q1)
		return result, nil
	}

	var q2t Quaternion

	if q1.Dot(q2) < 0.0 {
		// For opposite quaternions, negate q2
		q2t.W = -q2.W
		q2t.X = -q2.X
		q2t.Y = -q2.Y
		q2t.Z = -q2.Z
	} else {
		q2t.Copy(q2)
	}

	// Perform linear interpolation
	result.W = q1.W + (q2t.W-q1.W)*percent
	result.X = q1.X + (q2t.X-q1.X)*percent
	result.Y = q1.Y + (q2t.Y-q1.Y)*percent
	result.Z = q1.Z + (q2t.Z-q1.Z)*percent

	// Normalize the result
	result.Normalize()

	return result, nil
}
