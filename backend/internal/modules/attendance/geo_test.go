package attendance

import "testing"

const sekolahLat = -6.2088
const sekolahLng = 106.8456

func TestHaversineMetersSamePoint(t *testing.T) {
	if d := HaversineMeters(sekolahLat, sekolahLng, sekolahLat, sekolahLng); d > 0.01 {
		t.Fatalf("distance to itself should be ~0, got %.2f", d)
	}
}

func TestHaversineMetersKnownDistance(t *testing.T) {
	// Roughly 111 meters north of the school.
	d := HaversineMeters(sekolahLat, sekolahLng, sekolahLat+0.001, sekolahLng)
	if d < 105 || d > 120 {
		t.Fatalf("expected ~111m, got %.2f", d)
	}
}

func TestEvaluatePositionInsideRadius(t *testing.T) {
	verdict := EvaluatePosition(sekolahLat+0.0005, sekolahLng, sekolahLat, sekolahLng, 100, false)
	if verdict.Result != ResultAccepted {
		t.Fatalf("expected accepted, got %s (%s)", verdict.Result, verdict.Reason)
	}
}

func TestEvaluatePositionOutsideRadius(t *testing.T) {
	verdict := EvaluatePosition(sekolahLat+0.01, sekolahLng, sekolahLat, sekolahLng, 100, false)
	if verdict.Result != ResultRejected {
		t.Fatalf("expected rejected, got %s", verdict.Result)
	}
	if verdict.Reason == "" {
		t.Fatal("rejected verdict must carry a reason")
	}
}

func TestEvaluatePositionMockLocationNeedsReview(t *testing.T) {
	verdict := EvaluatePosition(sekolahLat, sekolahLng, sekolahLat, sekolahLng, 100, true)
	if verdict.Result != ResultNeedsReview {
		t.Fatalf("expected needs_review, got %s", verdict.Result)
	}
}
