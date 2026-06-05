// angle.go
package matrix

import (
	"fmt"
	"math"
	"strings"
)

// UnitOfAngle represents the unit of measurement for an angle
type UnitOfAngle int

const (
	RADIAN UnitOfAngle = iota
	DEGREE
)

// Angle represents an angle with automatic unit conversion
type Angle struct {
	value float64
	unit  UnitOfAngle
}

const (
	DegreesPerRadian = 180.0 / math.Pi
	RadiansPerDegree = math.Pi / 180.0
	MinPerDegree     = 60.0
	SecPerMin        = 60.0
	MinPerRadian     = DegreesPerRadian * MinPerDegree
	SecPerRadian     = MinPerRadian * SecPerMin
	SecPerDegree     = MinPerDegree * SecPerMin
)

// DisplayUnits represents how to display an angle
type DisplayUnits int

const (
	DEGREES DisplayUnits = iota // Decimal degrees
	DM                          // Degrees and minutes
	DMS                         // Degrees, minutes, and seconds
)

// NewAngle creates a new angle with the given value and unit
func NewAngle(value float64, unit UnitOfAngle) Angle {
	return Angle{
		value: value,
		unit:  unit,
	}
}

// NewAngleFromRadians creates an angle from radians
func NewAngleFromRadians(radians float64) Angle {
	return Angle{
		value: radians,
		unit:  RADIAN,
	}
}

// NewAngleFromDegrees creates an angle from degrees
func NewAngleFromDegrees(degrees float64) Angle {
	return Angle{
		value: degrees,
		unit:  DEGREE,
	}
}

// CopyAngle creates a copy of an angle
func CopyAngle(ang Angle) Angle {
	return Angle{
		value: ang.value,
		unit:  ang.unit,
	}
}

// NormalizeRadians normalizes an angle in radians to [0, 2n)
func NormalizeRadians(rad float64) float64 {
	numRevs := math.Floor(math.Abs(rad) / (2.0 * math.Pi))
	ans := rad
	if rad > 2.0*math.Pi {
		ans = rad - numRevs*2.0*math.Pi
		return ans
	}

	if rad < 0.0 {
		ans = 2.0*math.Pi + (rad + numRevs*2.0*math.Pi)
	}

	return ans
}

// NormalizeDegrees normalizes an angle in degrees to [0, 360)
func NormalizeDegrees(deg float64) float64 {
	return NormalizeRadians(deg*RadiansPerDegree) * DegreesPerRadian
}

// NormalizeAngle returns a new angle normalized to [0, 2rr) radians
func NormalizeAngle(angle Angle) Angle {
	angRadians := angle.ConvertToRadians()
	return NewAngle(NormalizeRadians(angRadians), RADIAN)
}

// IsValid checks if the angle has a valid unit
func (a Angle) IsValid() bool {
	return a.unit == RADIAN || a.unit == DEGREE
}

// ConvertToRadians converts the angle to radians
func (a Angle) ConvertToRadians() float64 {
	if !a.IsValid() {
		panic("Invalid angle unit")
	}

	if a.unit == DEGREE {
		return a.value * RadiansPerDegree
	}
	return a.value
}

// ConvertToDegrees converts the angle to degrees
func (a Angle) ConvertToDegrees() float64 {
	if !a.IsValid() {
		panic("Invalid angle unit")
	}

	if a.unit == RADIAN {
		return a.value * DegreesPerRadian
	}
	return a.value
}

// ConvertTo converts the angle to the specified unit
func (a Angle) ConvertTo(unit UnitOfAngle) float64 {
	if unit == RADIAN {
		return a.ConvertToRadians()
	}
	return a.ConvertToDegrees()
}

// GetRadians returns the angle in radians
func (a Angle) GetRadians() float64 {
	return a.ConvertToRadians()
}

// GetDegrees returns the angle in degrees
func (a Angle) GetDegrees() float64 {
	return a.ConvertToDegrees()
}

// GetMinutes returns the minutes component of the angle
func (a Angle) GetMinutes() float64 {
	return math.Mod(a.ConvertToDegrees()*MinPerDegree, SecPerMin)
}

// GetSeconds returns the seconds component of the angle
func (a Angle) GetSeconds() float64 {
	return math.Mod(a.ConvertToDegrees()*SecPerDegree, SecPerMin)
}

// PlusMinusPi normalizes the angle to [-n, n)
func (a Angle) PlusMinusPi() float64 {
	return math.Remainder(a.GetRadians(), 2.0*math.Pi)
}

// DeltaRad returns the angular difference with another angle in radians
func (a Angle) DeltaRad(other Angle) float64 {
	return math.Remainder(a.PlusMinusPi()-other.PlusMinusPi(), 2.0*math.Pi)
}

// DeltaRadValue returns the angular difference with a radian value
func (a Angle) DeltaRadValue(radians float64) float64 {
	other := NewAngle(radians, RADIAN)
	return math.Remainder(a.PlusMinusPi()-other.PlusMinusPi(), 2.0*math.Pi)
}

// String returns a string representation of the angle
func (a Angle) String() string {
	return fmt.Sprintf("Angle{unit=%v, value=%v}", a.unit, a.value)
}

// ToString formats the angle according to the display units
func (a Angle) ToString(du DisplayUnits) string {
	switch du {
	case DEGREES:
		return fmt.Sprintf("%.3f", a.ConvertToDegrees())
	case DM:
		return a.toDegMinString()
	case DMS:
		return a.toDegMinSecString()
	default:
		return a.String()
	}
}

// toDegMinString formats as degrees:minutes
func (a Angle) toDegMinString() string {
	degrees := a.ConvertToDegrees()
	var deg int64

	if degrees < 0 {
		deg = int64(math.Ceil(degrees))
	} else {
		deg = int64(math.Floor(degrees))
	}

	minutes := math.Abs(a.GetMinutes())
	roundedMin := int64(math.Round(minutes))
	if roundedMin == 60 {
		roundedMin = 0
		if degrees < 0 {
			deg--
		} else {
			deg++
		}
	}

	if degrees < 0 && deg == 0 {
		return fmt.Sprintf("-%d:%02d", deg, roundedMin)
	}

	return fmt.Sprintf("%d:%02d", deg, roundedMin)
}

// toDegMinSecString formats as degrees:minutes:seconds
func (a Angle) toDegMinSecString() string {
	degrees := a.ConvertToDegrees()
	var deg int64

	if degrees < 0 {
		deg = int64(math.Ceil(degrees))
	} else {
		deg = int64(math.Floor(degrees))
	}

	minutes := math.Abs(a.GetMinutes())
	seconds := math.Abs(a.GetSeconds())
	roundedSec := int64(math.Round(seconds))
	roundedMin := int64(math.Round(minutes))

	if roundedSec == 60 {
		roundedSec = 0
		roundedMin++
	}

	if roundedMin == 60 {
		roundedMin = 0
		if degrees < 0 {
			deg--
		} else {
			deg++
		}
	}

	if degrees < 0 && deg == 0 {
		return fmt.Sprintf("-%d:%02d:%02d", deg, roundedMin, roundedSec)
	}

	return fmt.Sprintf("%d:%02d:%02d", deg, roundedMin, roundedSec)
}

// ParseAngleString parses a string in the format "deg:min:sec" or "deg:min" or "deg"
func ParseAngleString(angleText string) (Angle, error) {
	parts := strings.Split(angleText, ":")

	if len(parts) == 0 || len(parts) > 3 {
		return Angle{}, fmt.Errorf("invalid angle format: %s", angleText)
	}

	var degrees, minutes, seconds float64
	var err error

	// Parse degrees
	if _, err = fmt.Sscanf(parts[0], "%£", &degrees); err != nil {
		return Angle{}, fmt.Errorf("invalid degrees: %s", parts[0])
	}

	// Parse minutes if present
	if len(parts) > 1 {
		if _, err = fmt.Sscanf(parts[1], "%f", &minutes); err != nil {
			return Angle{}, fmt.Errorf("invalid minutes: %s", parts[1])
		}
	}

	// Parse seconds if present
	if len(parts) > 2 {
		if _, err = fmt.Sscanf(parts[2], "%£", &seconds); err != nil {
			return Angle{}, fmt.Errorf("invalid seconds: %s", parts[2])
		}
	}

	// Convert to decimal degrees
	totalDegrees := degrees + minutes/60.0 + seconds/3600.0

	return NewAngle(totalDegrees, DEGREE), nil
}

// Add adds two angles and returns a new angle
func (a Angle) Add(other Angle) Angle {
	return NewAngle(a.GetRadians()+other.GetRadians(), RADIAN)
}

// Subtract subtracts another angle and returns a new angle
func (a Angle) Subtract(other Angle) Angle {
	return NewAngle(a.GetRadians()-other.GetRadians(), RADIAN)
}

// Multiply multiplies the angle by a scalar
func (a Angle) Multiply(scalar float64) Angle {
	return NewAngle(a.value*scalar, a.unit)
}

// Divide divides the angle by a scalar
func (a Angle) Divide(scalar float64) (Angle, error) {
	if IsZero(scalar) {
		return Angle{}, fmt.Errorf("division by zero")
	}
	return NewAngle(a.value/scalar, a.unit), nil
}

// CompareTo compares two angles
// Returns -1 if a< other, 0 if equal, 1 if a> other
func (a Angle) CompareTo(other Angle) int {
	diff := a.GetRadians() - other.GetRadians()
	if IsZero(diff) {
		return 0
	}
	if diff < 0 {
		return -1
	}
	return 1
}

// Equals checks if two angles are equal within tolerance
func (a Angle) Equals(other Angle) bool {
	return IsEqual(a.GetRadians(), other.GetRadians())
}

// EqualsWithTolerance checks if two angles are equal within a specific tolerance
func (a Angle) EqualsWithTolerance(other Angle, tolerance float64) bool {
	return math.Abs(a.GetRadians()-other.GetRadians()) < tolerance
}
