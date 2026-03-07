package geospatial

import (
	"fmt"
	"math"
)

const earthRadiusMeters = 6371000.0

type Point struct {
	Lat float64
	Lng float64
}

func Distance(p1, p2 Point) float64 {
	lat1Rad := degreesToRadians(p1.Lat)
	lat2Rad := degreesToRadians(p2.Lat)
	deltaLat := degreesToRadians(p2.Lat - p1.Lat)
	deltaLng := degreesToRadians(p2.Lng - p1.Lng)

	a := math.Sin(deltaLat/2)*math.Sin(deltaLat/2) +
		math.Cos(lat1Rad)*math.Cos(lat2Rad)*
			math.Sin(deltaLng/2)*math.Sin(deltaLng/2)

	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))

	return earthRadiusMeters * c
}

func IsWithinRadius(center, p Point, radiusMeters float64) bool {
	return Distance(center, p) <= radiusMeters
}

func Bearing(p1, p2 Point) float64 {
	lat1Rad := degreesToRadians(p1.Lat)
	lat2Rad := degreesToRadians(p2.Lat)
	deltaLng := degreesToRadians(p2.Lng - p1.Lng)

	y := math.Sin(deltaLng) * math.Cos(lat2Rad)
	x := math.Cos(lat1Rad)*math.Sin(lat2Rad) -
		math.Sin(lat1Rad)*math.Cos(lat2Rad)*math.Cos(deltaLng)

	bearing := math.Atan2(y, x)
	bearingDegrees := radiansToDegrees(bearing)

	return math.Mod(bearingDegrees+360, 360)
}

func DestinationPoint(start Point, bearingDegrees, distanceMeters float64) Point {
	bearingRad := degreesToRadians(bearingDegrees)
	angularDistance := distanceMeters / earthRadiusMeters

	lat1Rad := degreesToRadians(start.Lat)
	lng1Rad := degreesToRadians(start.Lng)

	lat2Rad := math.Asin(
		math.Sin(lat1Rad)*math.Cos(angularDistance) +
			math.Cos(lat1Rad)*math.Sin(angularDistance)*math.Cos(bearingRad),
	)

	lng2Rad := lng1Rad + math.Atan2(
		math.Sin(bearingRad)*math.Sin(angularDistance)*math.Cos(lat1Rad),
		math.Cos(angularDistance)-math.Sin(lat1Rad)*math.Sin(lat2Rad),
	)

	return Point{
		Lat: radiansToDegrees(lat2Rad),
		Lng: radiansToDegrees(lng2Rad),
	}
}

func IsMoving(speedKmh, threshold float64) bool {
	return speedKmh > threshold
}

func CalculateETA(distanceMeters, currentSpeedKmh float64) int {
	if currentSpeedKmh < 5.0 {
		return -1
	}

	speedMps := currentSpeedKmh / 3.6
	etaSeconds := distanceMeters / speedMps
	return int(etaSeconds)
}

func ValidateGPSCoordinates(lat, lng float64) bool {
	return lat >= -90 && lat <= 90 && lng >= -180 && lng <= 180
}

func PostGISPoint(lat, lng float64) string {
	return fmt.Sprintf("SRID=4326;POINT(%f %f)", lng, lat)
}

func PostGISLineString(points []Point) string {
	if len(points) < 2 {
		return ""
	}

	lineString := "SRID=4326;LINESTRING("
	for i, p := range points {
		if i > 0 {
			lineString += ","
		}
		lineString += fmt.Sprintf("%f %f", p.Lng, p.Lat)
	}
	lineString += ")"
	return lineString
}

func degreesToRadians(degrees float64) float64 {
	return degrees * math.Pi / 180.0
}

func radiansToDegrees(radians float64) float64 {
	return radians * 180.0 / math.Pi
}
