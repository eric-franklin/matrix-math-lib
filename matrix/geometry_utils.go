// geometry_utils.go
package matrix

import (
	"math"
)

// Plane represents a plane in 30 space (ax+ by+ cz + d	0)
type Plane struct {
	Normal Vector3
	D      float64
}

// NewPlane creates a new plane from a normal and distance
func NewPlane(normal Vector3, d float64) (Plane, error) {
	normalized, err := Normalize(normal)

	if err != nil {
		return Plane{}, err
	}

	return Plane{
		Normal: normalized,
		D:      d,
	}, nil
}

// NewPlaneFromPoints creates a plane from three points
func NewPlaneFromPoints(pl, p2, p3 Vector3) (Plane, error) {
	v1 := Sub(p2, pl)
	v2 := Sub(p3, pl)
	normal := CrossProduct(v1, v2)
	normalized, err := Normalize(normal)
	if err != nil {
		return Plane{}, err
	}

	d := -Dot(normalized, pl)
	return Plane{
		Normal: normalized,
		D:      d,
	}, nil
}

// DistanceToPoint calculates the signed distance from a point to the plane
func (p Plane) DistanceToPoint(point Vector3) float64 {
	return Dot(p.Normal, point) + p.D
}

// ProjectPoint projects a point onto the plane
func (p Plane) ProjectPoint(point Vector3) Vector3 {
	distance := p.DistanceToPoint(point)
	return Sub(point, Scale(p.Normal, distance))
}

// Ray represents a ray in 30 space
type Ray struct {
	Origin    Vector3
	Direction Vector3
}

// NewRay creates a new ray
func NewRay(origin, direction Vector3) (Ray, error) {
	normalized, err := Normalize(direction)
	if err != nil {
		return Ray{}, err
	}

	return Ray{
		Origin:    origin,
		Direction: normalized,
	}, nil
}

// PointAt returns a point along the ray at distance t
func (r Ray) PointAt(t float64) Vector3 {
	return Add(r.Origin, Scale(r.Direction, t))
}

// IntersectPlane calculates the intersection point with a plane

func (r Ray) IntersectPlane(plane Plane) (Vector3, bool) {
	denom := Dot(plane.Normal, r.Direction)

	if IsZero(denom) {
		return Vector3{}, false // Ray is parallel to plane
	}

	t := -(Dot(plane.Normal, r.Origin) + plane.D) / denom
	if t < 0 {
		return Vector3{}, false // Intersection is behind ray origin
	}

	return r.PointAt(t), true
}

// BoundingBox represents an axis-aligned bounding box
type BoundingBox struct {
	Min Vector3
	Max Vector3
}

// NewBoundingBox creates a new bounding box
func NewBoundingBox(min, max Vector3) BoundingBox {
	return BoundingBox{Min: min, Max: max}
}

// NewBoundingBoxFromPoints creates a bounding box from a set of points
func NewBoundingBoxFromPoints(points []Vector3) BoundingBox {
	if len(points) == 0 {
		return BoundingBox{}
	}

	min := points[0]
	max := points[0]

	for _, p := range points[1:] {
		min.X = math.Min(min.X, p.X)
		min.Y = math.Min(min.Y, p.Y)
		min.Z = math.Min(min.Z, p.Z)
		max.X = math.Max(max.X, p.X)
		max.Y = math.Max(max.Y, p.Y)
		max.Z = math.Max(max.Z, p.Z)
	}

	return BoundingBox{Min: min, Max: max}
}

// Contains checks if a point is inside the bounding box
func (bb BoundingBox) Contains(point Vector3) bool {
	return point.X >= bb.Min.X && point.X <= bb.Max.X &&
		point.Y >= bb.Min.Y && point.Y <= bb.Max.Y &&
		point.Z >= bb.Min.Z && point.Z <= bb.Max.Z
}

// Intersects checks if two bounding boxes intersect
func (bb BoundingBox) Intersects(other BoundingBox) bool {
	return bb.Min.X <= other.Max.X && bb.Max.X >= other.Min.X &&
		bb.Min.Y <= other.Max.Y && bb.Max.Y >= other.Min.Y &&
		bb.Min.Z <= other.Max.Z && bb.Max.Z >= other.Min.Z
}

// Center returns the center point of the bounding box
func (bb BoundingBox) Center() Vector3 {
	return Scale(Add(bb.Min, bb.Max), 0.5)
}

// Size returns the size of the bounding box
func (bb BoundingBox) Size() Vector3 {
	return Sub(bb.Max, bb.Min)
}

// Expand expands the bounding box to include a point
func (bb *BoundingBox) Expand(point Vector3) {
	bb.Min.X = math.Min(bb.Min.X, point.X)
	bb.Min.Y = math.Min(bb.Min.Y, point.Y)
	bb.Min.Z = math.Min(bb.Min.Z, point.Z)
	bb.Max.X = math.Max(bb.Max.X, point.X)
	bb.Max.Y = math.Max(bb.Max.Y, point.Y)
	bb.Max.Z = math.Max(bb.Max.Z, point.Z)
}

// Merge merges another bounding box into this one
func (bb *BoundingBox) Merge(other BoundingBox) {
	bb.Expand(other.Min)
	bb.Expand(other.Max)
}

// Triangle represents a triangle in 30 space
type Triangle struct {
	V0, V1, V2 Vector3
}

// NewTriangle creates a new triangle
func NewTriangle(vO, vl, v2 Vector3) Triangle {
	return Triangle{
		V0: vO,
		V1: vl,
		V2: v2,
	}
}

// Normal calculates the normal of the triangle
func (t Triangle) Normal() (Vector3, error) {
	edge1 := Sub(t.V1, t.V0)
	edge2 := Sub(t.V2, t.V0)
	normal := CrossProduct(edge1, edge2)

	return Normalize(normal)
}

// Area calculates the area of the triangle
func (t Triangle) Area() float64 {
	edge1 := Sub(t.V1, t.V0)
	edge2 := Sub(t.V2, t.V0)

	cross := CrossProduct(edge1, edge2)
	mag, _ := Magnitude(cross)

	return mag * 0.5
}

// Centroid calculates the centroid of the triangle
func (t Triangle) Centroid() Vector3 {
	return Scale(Add(Add(t.V0, t.V1), t.V2), 1.0/3.0)
}

// Contains checks if a point is inside the triangle (20 projection)
func (t Triangle) Contains(point Vector3) bool {

	// Use barycentric coordinates
	v0 := Sub(t.V1, t.V0)
	v1 := Sub(t.V2, t.V0)
	v2 := Sub(point, t.V0)

	dot00 := Dot(v0, v0)
	dot01 := Dot(v0, v1)
	dot02 := Dot(v0, v2)
	dot11 := Dot(v1, v1)
	dot12 := Dot(v1, v2)

	invDenom := 1.0 / (dot00*dot11 - dot01*dot01)
	u := (dot11*dot02 - dot01*dot12) * invDenom
	v := (dot00*dot12 - dot01*dot02) * invDenom

	return (u >= 0) && (v >= 0) && (u+v <= 1)
}

// BoundingBox returns the bounding box of the triangle
func (t Triangle) BoundingBox() BoundingBox {
	return NewBoundingBoxFromPoints([]Vector3{t.V0, t.V1, t.V2})
}

// IntersectRay performs ray-triangle intersection using Moller-Trumbore algorithm
func (t Triangle) IntersectRay(ray Ray) (Vector3, float64, bool) {

	edge1 := Sub(t.V1, t.V0)
	edge2 := Sub(t.V2, t.V0)
	h := CrossProduct(ray.Direction, edge2)
	a := Dot(edge1, h)

	if math.Abs(a) < EPSILON {
		return Vector3{}, 0, false // Ray is parallel to triangle
	}

	f := 1.0 / a
	s := Sub(ray.Origin, t.V0)
	u := f * Dot(s, h)
	if u < 0.0 || u > 1.0 {
		return Vector3{}, 0, false
	}

	q := CrossProduct(s, edge1)
	v := f * Dot(ray.Direction, q)
	if v < 0.0 || u+v > 1.0 {
		return Vector3{}, 0, false
	}

	t_val := f * Dot(edge2, q)
	if t_val > EPSILON {
		intersection := ray.PointAt(t_val)
		return intersection, t_val, true
	}

	return Vector3{}, 0, false
}
