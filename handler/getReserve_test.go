package handler

import (
	"strings"
	"testing"
)

func TestPrepareReserveShift(t *testing.T) {
	cases := []struct{ in, time, shift string }{
		{"8:30", "08:30", "صبح"},
		{"00:00", "00:00", "صبح"},
		{"12:00", "12:00", "صبح"},
		{"13:59", "13:59", "صبح"},
		{"14:00", "14:00", "عصر"},
		{"23:59 ", "23:59", "عصر"},
	}
	for _, c := range cases {
		r := ReserveModel{ReserveDate: "1405/09/18", ReserveTime: c.in}
		if err := prepareReserve(&r); err != nil {
			t.Fatalf("%q: %v", c.in, err)
		}
		if r.ReserveTime != c.time || !strings.HasSuffix(r.ShiftName, c.shift) {
			t.Errorf("%q: got %q %q", c.in, r.ReserveTime, r.ShiftName)
		}
	}
}

func TestPrepareReserveBadData(t *testing.T) {
	for _, r := range []ReserveModel{
		{ReserveDate: "1405/09/18", ReserveTime: ""},
		{ReserveDate: "14050918", ReserveTime: "10:00"},
		{ReserveDate: "1405/13/01", ReserveTime: "10:00"},
	} {
		if prepareReserve(&r) == nil {
			t.Errorf("accepted %q %q", r.ReserveDate, r.ReserveTime)
		}
	}
}

func TestSortReserves(t *testing.T) {
	list := []ReserveModel{
		{DoctorFullName: "c", Speciality: "x", ReserveDate: "1405/09/19", ReserveTime: "08:00"},
		{DoctorFullName: "b", Speciality: "x", ReserveDate: "1405/09/18", ReserveTime: "10:30"},
		{DoctorFullName: "a", Speciality: "x", ReserveDate: "1405/09/18", ReserveTime: "08:00"},
	}
	sortReserves(list)
	got := list[0].DoctorFullName + list[1].DoctorFullName + list[2].DoctorFullName
	if got != "abc" {
		t.Errorf("order = %s", got)
	}
}
