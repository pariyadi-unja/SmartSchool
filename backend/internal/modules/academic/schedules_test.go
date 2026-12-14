package academic

import "testing"

func TestSlotsConflictSameDayOverlap(t *testing.T) {
	a := ScheduleSlot{Day: 1, From: "07:00", To: "08:30", Room: "R1"}
	b := ScheduleSlot{Day: 1, From: "08:00", To: "09:30", Room: "R1"}
	if !SlotsConflict(a, b) {
		t.Fatal("overlapping slots on the same day should conflict")
	}
}

func TestSlotsConflictTouching(t *testing.T) {
	a := ScheduleSlot{Day: 1, From: "07:00", To: "08:30"}
	b := ScheduleSlot{Day: 1, From: "08:30", To: "10:00"}
	if SlotsConflict(a, b) {
		t.Fatal("back-to-back slots should not conflict")
	}
}

func TestSlotsConflictDifferentDay(t *testing.T) {
	a := ScheduleSlot{Day: 1, From: "07:00", To: "08:30"}
	b := ScheduleSlot{Day: 2, From: "07:00", To: "08:30"}
	if SlotsConflict(a, b) {
		t.Fatal("different days should not conflict")
	}
}

func TestSlotsConflictIgnoresRooms(t *testing.T) {
	// Room membership is resolved by the preselecting query; the pure function
	// only judges day + time overlap.
	a := ScheduleSlot{Day: 1, From: "07:00", To: "08:30", Room: "R1"}
	b := ScheduleSlot{Day: 1, From: "07:00", To: "08:30", Room: "R2"}
	if !SlotsConflict(a, b) {
		t.Fatal("same-day overlapping times should conflict regardless of room")
	}
}

func TestValidTime(t *testing.T) {
	cases := map[string]bool{
		"07:00": true,
		"23:59": true,
		"24:00": false,
		"7:00":  false,
		"0700":  false,
		"12:60": false,
		"ab:cd": false,
	}
	for input, want := range cases {
		if got := validTime(input); got != want {
			t.Errorf("validTime(%q) = %v, want %v", input, got, want)
		}
	}
}
