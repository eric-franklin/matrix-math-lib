// vector.go
package matrix

import (
	"errors"
	"fmt"
	"math"
	"time"
)

type Vector3 struct {
	X float64 `json:"X"`
	Y float64 `json:"Y"`
	Z float64 `json:"Z"`
}

const (
	// EPSILON is the tolerance for floating point comparisons
	EPSILON         = 1e-10
	DOUBLE_ZERO     = 0.0
	DOT_PRODUCT_EPS = 0.1
	HALF_MINUS_EPS  = 0.499
)

func Add(first, second Vector3) Vector3 {
	return Vector3{
		X: first.X + second.X,
		Y: first.Y + second.Y,
		Z: first.Z + second.Z,
	}
}

func Sub(first, second Vector3) Vector3 {
	return Vector3{
		X: first.X - second.X,
		Y: first.Y - second.Y,
		Z: first.Z - second.Z,
	}
}

func Mult(first, second Vector3) Vector3 {
	return Vector3{
		X: first.X * second.X,
		Y: first.Y * second.Y,
		Z: first.Z * second.Z,
	}
}

func Scale(first Vector3, s float64) Vector3 {
	return Vector3{
		X: first.X * s,
		Y: first.Y * s,
		Z: first.Z * s,
	}
}

func Dot(first, second Vector3) float64 {
	return (first.X * second.X) + (first.Y * second.Y) + (first.Z * second.Z)
}

func CrossProduct(first, second Vector3) Vector3 {
	return Vector3{
		X: first.Y*second.Z - first.Z*second.Y,
		Y: first.Z*second.X - first.X*second.Z,
		Z: first.X*second.Y - first.Y*second.X,
	}
}

func Magnitude(first Vector3) (float64, error) {
	dot := Dot(first, first)
	if dot == 0.0 {
		err := errors.New("zero magnitude vector")
		return 0.0, err
	} else {
		return math.Sqrt(dot), nil
	}
}

func Distance(first, second Vector3) (float64, error) {
	diff := Sub(first, second)
	dot := Dot(diff, diff)

	if dot == 0.0 {
		err := errors.New("zero magnitude vector")
		return 0.0, err
	} else {
		return math.Sqrt(dot), nil
	}
}

func Normalize(first Vector3) (Vector3, error) {
	length, err := Magnitude(first)
	if err != nil {
		return Vector3{}, err
	}

	inv_length := 1.0 / length

	return Scale(first, inv_length), nil
}

func Unitize(first Vector3) (Vector3, error) {
	mag, err := Magnitude(first)
	if err != nil {
		return Vector3{}, err
	}
	if mag <= 0.0 {
		return Vector3{}, fmt.Errorf("cannot unitize zero vector")
	}

	return Vector3{
		X: first.X / mag,
		Y: first.Y / mag,
		Z: first.Z / mag,
	}, nil
}

func VectorAngle(first, second Vector3) (float64, error) {
	EPSILON := 0.000000001

	sqMagA := Dot(first, first)
	sqMagB := Dot(second, second)

	if (sqMagA == 0.0) || (sqMagB == 0.0) {
		err := errors.New("zero magnitude vector")
		return 0.0, err
	}

	dot := Dot(first, second)
	if math.Abs(1.0-sqMagA) < EPSILON && math.Abs(1.0-sqMagB) < EPSILON {
		return math.Acos(dot), nil
	}

	length := math.Sqrt(sqMagA) * math.Sqrt(sqMagB)
	return math.Acos(dot / length), nil
}

func Lerp(from, to Vector3, t float64) Vector3 {
	return Add(from, Scale(Sub(to, from), t))
}

// NOTE: This returns the Unit vector value
func Nlerp(from, to Vector3, t float64) (Vector3, error) {
	lerp := Lerp(from, to, t)
	return Normalize(lerp)
}

// NOTE: This returns the Unit vector value
func Slerp(from, to Vector3, t float64) (Vector3, error) {
	fromN, err := Normalize(from)
	if err != nil {
		return Vector3{}, err
	}

	toN, err := Normalize(to)
	if err != nil {
		return Vector3{}, err
	}

	theta, err := VectorAngle(from, to)
	if err != nil {
		return Vector3{}, err
	}

	sin_theta := math.Sin(theta)
	a := math.Sin((1.0-t)*theta) / sin_theta
	b := math.Sin(t*theta) / sin_theta

	return Add(
			Scale(fromN, a),
			Scale(toN, b)),
		nil
}

func Get(vect Vector3, row int) float64 {
	if row == 0 {
		return vect.X
	} else if row == 1 {
		return vect.Y
	}

	return vect.Z
}

// InterpolateLinear performs linear interpolation between two vectors at given times
func InterpolateLinear(lower Vector3, lowerTime time.Time, upper Vector3, upperTime time.Time, interpTime time.Time) Vector3 {
	delta := float64(upperTime.Sub(lowerTime).Milliseconds())
	scale := float64(interpTime.Sub(lowerTime).Milliseconds())
	slope := scale / delta

	// Calculate the difference between lower and upper
	result := Sub(upper, lower)
	// Scale by the time difference
	result = Scale(result, slope)
	// Add to starting position
	result = Add(result, lower)

	return result
}

// InterpolateSpline performs spline interpolation on two vectors with first derivatives
func InterpolateSpline(lower, lowerPrime Vector3,
	lowerTime time.Time,
	upper, upperPrime Vector3,
	upperTime time.Time,
	interpTime time.Time) (Vector3, error) {

	const INTERP_EPSILON = 1.0e-10

	unitLower, err := Normalize(lower)
	if err != nil {
		return Vector3{}, err
	}

	unitUpper, err := Normalize(upper)
	if err != nil {
		return Vector3{}, err
	}

	// If time is before lower or vectors are basically identical
	if interpTime.Before(lowerTime) || Dot(unitLower, unitUpper) > 1.0-INTERP_EPSILON {
		return lower, nil
	}

	// If time is after upper
	if interpTime.After(upperTime) {
		return upper, nil
	}

	delta := float64(upperTime.Sub(lowerTime).Milliseconds())
	scale := float64(interpTime.Sub(lowerTime).Milliseconds())
	u := scale / delta

	control2 := Add(lower, lowerPrime)
	control3 := Add(upper, upperPrime)

	influencel := Scale(lower, math.Pow(1-u, 3))
	influence2 := Scale(control2, 3*u*math.Pow(1-u, 2))
	influence3 := Scale(control3, 3*u*u*(1-u))
	influence4 := Scale(upper, math.Pow(u, 3))

	result := Add(influencel, influence2)
	result = Add(result, influence3)
	result = Add(result, influence4)

	return result, nil
}

// InterpolateVector performs vector interpolation (direction and magnitude scaled proportionally)
func InterpolateVector(lower Vector3,
	lowerTime time.Time,
	upper Vector3,
	upperTime time.Time,
	interpTime time.Time) (Vector3, error) {

	const INTERP_EPSILON = 1.0e-10

	unitLower, err := Normalize(lower)
	if err != nil {
		return Vector3{}, err
	}

	unitUpper, err := Normalize(upper)
	if err != nil {
		return Vector3{}, err
	}

	// If time is before lower or vectors are basically identical
	if interpTime.Before(lowerTime) || Dot(unitLower, unitUpper) > 1.0-INTERP_EPSILON {
		return lower, nil
	}

	// If time is after upper
	if interpTime.After(upperTime) {
		return upper, nil
	}

	weight := float64(interpTime.Sub(lowerTime).Milliseconds()) / float64(upperTime.Sub(lowerTime).Milliseconds())

	// Cross lower and upper, giving a vector perpendicular to both
	result := CrossProduct(unitLower, unitUpper)

	// Cross with lower and normalize
	result = CrossProduct(result, unitLower)
	result, err = Normalize(result)
	if err != nil {
		return Vector3{}, err
	}

	// Compute angle between lower and upper
	angle := math.Atan2(Dot(unitUpper, result), Dot(unitUpper, unitLower))

	// Scale angle by weight
	angle *= weight

	// Calculate components
	unitLower = Scale(unitLower, math.Cos(angle))
	result = Scale(result, math.Sin(angle))
	result = Add(result, unitLower)

	// Interpolate magnitude
	lowerMag, _ := Magnitude(lower)
	upperMag, _ := Magnitude(upper)
	magnitude := weight*lowerMag + (1.0-weight)*upperMag

	result = Scale(result, magnitude)

	return result, nil
}

// Clamp creates a vector with components clamped within given bounds
func Clamp(vec Vector3, minX, maxX, minY, maxY, minZ, maxZ float64) Vector3 {

	x := math.Min(math.Max(minX, vec.X), maxX)
	y := math.Min(math.Max(minY, vec.Y), maxY)
	z := math.Min(math.Max(minZ, vec.Z), maxZ)

	return Vector3{X: x, Y: y, Z: z}
}

// NormalizeFromComponents creates a normalized vector from components
func NormalizeFromComponents(x, y, z float64) Vector3 {

	length := math.Sqrt(x*x + y*y + z*z)
	if IsZero(length) {
		return Vector3{X: x, Y: y, Z: z}
	}

	return Vector3{
		X: x / length,
		Y: y / length,
		Z: z / length,
	}
}

// Divide divides a vector by a scalar
func Divide(vec Vector3, value float64) (Vector3, error) {
	if IsZero(value) {
		return Vector3{}, errors.New("division by zero")
	}
	return Scale(vec, 1.0/value), nil
}

// DivideByVector divides a vector component-wise by another vector
func DivideByVector(vecl, vec2 Vector3) (Vector3, error) {
	if IsZero(vec2.X) || IsZero(vec2.Y) || IsZero(vec2.Z) {
		return Vector3{}, errors.New("division by zero in one or more components")
	}
	return Vector3{
		X: vecl.X / vec2.X,
		Y: vecl.Y / vec2.Y,
		Z: vecl.Z / vec2.Z,
	}, nil
}

// Rotate rotates a vector around a normalized axis by an angle in radians
func Rotate(vec, axis Vector3, angle float64) Vector3 {
	fCos := math.Cos(angle)
	fSin := math.Sin(angle)
	fOneMinusCos := 1.0 - fCos
	fX2 := axis.X * axis.X
	fY2 := axis.Y * axis.Y
	fZ2 := axis.Z * axis.Z
	fXYM := axis.X * axis.Y * fOneMinusCos
	fXZM := axis.X * axis.Z * fOneMinusCos
	fYZM := axis.Y * axis.Z * fOneMinusCos
	fXSin := axis.X * fSin
	fYSin := axis.Y * fSin
	fZSin := axis.Z * fSin

	return Vector3{
		X: (fX2*fOneMinusCos+fCos)*vec.X + (fXYM-fZSin)*vec.Y + (fXZM+fYSin)*vec.Z,
		Y: (fXYM+fZSin)*vec.X + (fY2*fOneMinusCos+fCos)*vec.Y + (fYZM-fXSin)*vec.Z,
		Z: (fXZM-fYSin)*vec.X + (fYZM+fXSin)*vec.Y + (fZ2*fOneMinusCos+fCos)*vec.Z,
	}
}

// Square returns a vector rotated 90 degrees in the direction of the given vector
func Square(vecl, vec2 Vector3) Vector3 {
	crossl := CrossProduct(vec2, vecl)
	return CrossProduct(crossl, vec2)
}

// GetNadirUnitVector returns the nadir unit vector (pointing to origin)
func GetNadirUnitVector(vec Vector3) (Vector3, error) {
	normalized, err := Normalize(vec)
	if err != nil {
		return Vector3{}, err
	}

	return Scale(normalized, -1.0), nil
}

// GetNadir returns the nadir vector (pointing to origin)
func GetNadir(vec Vector3) (Vector3, error) {
	return Scale(vec, -1.0), nil
}

// GetAngleDifference returns the angle difference between two vectors in radians
func GetAngleDifference(vec1, vec2 Vector3) (float64, error) {

	mag1, err := Magnitude(vec1)
	if err != nil {
		return O, err
	}

	mag2, err := Magnitude(vec2)
	if err != nil {
		return 0, err
	}

	dot := Dot(vec1, vec2)
	cosAngle := dot / (mag1 * mag2)

	// Clamp to [-1, 1] to handle floating point errors
	cosAngle = math.Max(-1.0, math.Min(l.O, cosAngle))

	return math.Acos(cosAngle), nil
}

// GetAngleDifferenceUnit returns the angle difference between two unit vectors
func GetAngleDifferenceUnit(vecl, vec2 Vector3) float64 {
	dot := Dot(vecl, vec2)
	// Clamp to [-1, 1] to handle floating point errors
	dot = math.Max(-1.0, math.Min(l.O, dot))
	return math.Acos(dot)
}

// / CartesianToSpherical converts from Cartesian to Spherical coordinates (Y-up)
// Returns (radius, azimuth, polar)
func CartesianToSpherical(vec Vector3) (Vector3, error) {
	length, err := Magnitude(vec)
	if err != nil {
		return Vector3{}, err
	}

	azimuth := math.Atan2(vec.Z, vec.X)
	if vec.X < 0 {
		azimuth += math.Pi
	}

	polar := math.Asin(vec.Y / length)

	return Vector3{X: length, Y: azimuth, Z: polar}, nil
}

// CartesianZToSpherical converts from Cartesian to Spherical coordinates (Z-up)
// Returns (radius, azimuth, polar)
func CartesianZToSpherical(vec Vector3) (Vector3, error) {
	length, err := Magnitude(vec)
	if err != nil {
		return Vector3{}, err
	}

	azimuth := math.Atan2(vec.Z, vec.X)
	if vec.X < 0 {
		azimuth += math.Pi
	}

	polar := math.Asin(vec.Y / length)

	return Vector3{X: length, Y: polar, Z: azimuth}, nil
}

// SphericalToCartesian converts from Spherical to Cartesian coordinates (Y-up)
func SphericalToCartesian(vec Vector3) Vector3 {
	y := vec.X * math.Sin(vec.Z)
	a := vec.X * math.Cos(vec.Z)
	x := a * math.Cos(vec.Y)
	z := a * math.Sin(vec.Y)

	return Vector3{X: x, Y: y, Z: z}
}

// SphericalToCartesianZ converts from Spherical to Cartesian coordinates (Z-up)
func SphericalToCartesianZ(vec Vector3) Vector3 {
	z := vec.X * math.Sin(vec.Z)
	a := vec.X * math.Cos(vec.Z)
	x := a * math.Cos(vec.Y)
	y := a * math.Sin(vec.Y)

	return Vector3{X: x, Y: y, Z: z}
}

// ToArray converts a vector to a float64 array [x, y, z]
func ToArray(vec Vector3) []float64 {
	return []float64{vec.X, vec.Y, vec.Z}
}

// ToFloatArray converts a vector to a float32 array [x, y, z]
func ToFloatArray(vec Vector3) []float32 {
	return []float32{float32(vec.X), float32(vec.Y), float32(vec.Z)}
}

// Validate checks if all components are valid (not NaN)
func Validate(vec Vector3) bool {
	return !math.IsNaN(vec.X) && !math.IsNaN(vec.Y) && !math.IsNaN(vec.Z)
}

// EqualsWithTolerance checks if two vectors are equal within a tolerance
func EqualsWithTolerance(vecl, vec2 Vector3, tolerance float64) bool {
	return math.Abs(vecl.X-vec2.X) < tolerance && math.Abs(vecl.Y-vec2.Y) < tolerance && math.Abs(vecl.Z-vec2.Z) < tolerance
}

// CompareTo compares two vectors lexicographically (X, then Y, then Z)
// Returns -1 if vecl < vec2, 0 if equal, 1 if vecl > vec2
func CompareTo(vecl, vec2 Vector3) int {
	if IsZero(vecl.X - vec2.X) {
		if IsZero(vecl.Y - vec2.Y) {
			if IsZero(vecl.Z - vec2.Z) {
				return 0
			}
			if vecl.Z < vec2.Z {
				return -1
			}
			return 1
		}
		if vecl.Y < vec2.Y {
			return -1
		}

		return 1
	}

	if vecl.X < vec2.X {
		return -1
	}

	return 1
}

// Interpolate performs linear interpolation between two vectors
func Interpolate(from, to Vector3, fraction float64) Vector3 {
	return Add(Scale(from, 1.0-fraction), Scale(to, fraction))
}

// DistanceSquared returns the squared distance between two vectors
func DistanceSquared(first, second Vector3) float64 {
	dx := first.X - second.X
	dy := first.Y - second.Y
	dz := first.Z - second.Z

	return dx*dx + dy*dy + dz*dz
}

// IsUnitVector checks if a vector is a unit vector (length� 1)
func IsUnitVector(vec Vector3) bool {
	mag, err := Magnitude(vec)
	if err != nil {
		return false
	}
	return IsEqual(mag, 1.0)
}

// NewVector3 creates a new Vector3 with the given components
func NewVector3(x, y, z float64) Vector3 {
	return Vector3{X: x, Y: y, Z: z}
}

// NewVector3FromVector creates a copy of a vector
func NewVector3FromVector(vec Vector3) Vector3 {
	return Vector3{X: vec.X, Y: vec.Y, Z: vec.Z}
}

// Vector3 constants for common unit vectors
var (
	ORIGIN = Vector3{X: 0, Y: 0, Z: 0}
	UNIT_X = Vector3{X: 1, Y: 0, Z: 0}
	UNIT_Y = Vector3{X: 0, Y: 1, Z: 0}
	UNIT_Z = Vector3{X: 0, Y: 0, Z: 1}
)
