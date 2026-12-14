package attendance

import "math"

const earthRadiusM = 6_371_000.0

// HaversineMeters returns the great-circle distance between two coordinates.
func HaversineMeters(lat1, lng1, lat2, lng2 float64) float64 {
	rad := math.Pi / 180
	phi1, phi2 := lat1*rad, lat2*rad
	dPhi := (lat2 - lat1) * rad
	dLambda := (lng2 - lng1) * rad

	a := math.Sin(dPhi/2)*math.Sin(dPhi/2) +
		math.Cos(phi1)*math.Cos(phi2)*math.Sin(dLambda/2)*math.Sin(dLambda/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
	return earthRadiusM * c
}

const (
	ResultAccepted    = "accepted"
	ResultNeedsReview = "needs_review"
	ResultRejected    = "rejected"
)

type PositionVerdict struct {
	Result   string
	Distance float64
	Reason   string
}

// EvaluatePosition applies the server-side geo-fence rule: the device must be
// within the school radius; a mock-location flag never rejects outright but
// always routes the submission to manual review.
func EvaluatePosition(lat, lng, schoolLat, schoolLng, radiusM float64, mockLocation bool) PositionVerdict {
	distance := HaversineMeters(lat, lng, schoolLat, schoolLng)

	switch {
	case mockLocation:
		return PositionVerdict{Result: ResultNeedsReview, Distance: distance,
			Reason: "mock location detected on device"}
	case distance <= radiusM:
		return PositionVerdict{Result: ResultAccepted, Distance: distance}
	default:
		return PositionVerdict{Result: ResultRejected, Distance: distance,
			Reason: "outside school attendance radius"}
	}
}
