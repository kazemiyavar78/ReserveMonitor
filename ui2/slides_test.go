package ui2

import (
	"fmt"
	"testing"

	"reservetimeWeek/handler"
)

func reserve(spec, date, clock string, n int) handler.ReserveModel {
	return handler.ReserveModel{DoctorFullName: fmt.Sprint("d", n), Speciality: spec, Column: spec, ReserveDate: date,
		ReserveTime: clock, ShiftName: "شنبه صبح", ReserveMaxCount: 10}
}

// هیچ پزشکی نباید گم یا تکراری شود و هیچ ستونی از صفحه بیرون نزند، حتی با تخصص‌های خیلی نامتوازن.
func TestBuildSlidesUnbalanced(t *testing.T) {
	in := []handler.ReserveModel{}
	n := 0
	for spec, count := range map[string]int{"a": 40, "b": 11, "c": 3, "d": 1} {
		for i := 0; i < count; i++ {
			n++
			in = append(in, reserve(spec, "1405/10/04", "09:00", n))
		}
	}
	for i := 0; i < 60; i++ {
		n++
		in = append(in, reserve(fmt.Sprintf("s%02d", i), "1405/10/04", "16:00", n))
	}

	slides := BuildSlides(in, handler.DefaultDisplaySettings(), "1405/10/03", "10:00")
	seen := map[string]int{}
	for _, s := range slides {
		if len(s.Columns) > columnCount {
			t.Fatalf("%d columns", len(s.Columns))
		}
		for _, column := range s.Columns {
			height := -s.Size.Gap
			for _, b := range column {
				height += s.Size.Head + len(b.Doctors)*s.Size.Row + s.Size.Gap
				for _, d := range b.Doctors {
					seen[d.Name]++
				}
			}
			if height > columnHeight {
				t.Fatalf("column height %d", height)
			}
		}
	}
	if len(seen) != len(in) {
		t.Fatalf("shown %d of %d", len(seen), len(in))
	}
	for name, times := range seen {
		if times != 1 {
			t.Fatalf("%s shown %d times", name, times)
		}
	}
}

func TestBuildSlidesShiftOrder(t *testing.T) {
	in := []handler.ReserveModel{
		reserve("a", "1405/10/04", "09:00", 1),
		reserve("a", "1405/10/03", "16:00", 2),
		reserve("a", "1405/10/03", "09:00", 3),
	}
	s := handler.DefaultDisplaySettings()
	if got := BuildSlides(in, s, "1405/10/03", "10:00"); len(got) != 3 || got[0].Columns[0][0].Doctors[0].Name != "d3" {
		t.Fatalf("morning: %+v", got)
	}
	// بعد از ظهر، صبح امروز حذف می‌شود.
	if got := BuildSlides(in, s, "1405/10/03", "15:00"); len(got) != 2 || got[0].Columns[0][0].Doctors[0].Name != "d2" {
		t.Fatalf("afternoon: %+v", got)
	}
	s.TodayColumnsOnly = true
	if got := BuildSlides(in, s, "1405/10/03", "10:00"); len(got) != 2 {
		t.Fatalf("today only: %d", len(got))
	}
}

func TestBuildNav(t *testing.T) {
	nav := BuildNav([]Slide{
		{Key: "1405/10/03|0", Label: "پنج‌شنبه ۳ دی · صبح", Today: true},
		{Key: "1405/10/03|0", Label: "پنج‌شنبه ۳ دی · صبح", Today: true},
		{Key: "1405/10/05|1", Label: "شنبه ۵ دی · عصر"},
	})
	if len(nav) != 2 || !nav[0].Today || nav[0].Shifts[1].Key != "" || nav[1].Name != "شنبه" || nav[1].Shifts[0].Key != "" || nav[1].Shifts[1].Key != "1405/10/05|1" {
		t.Fatalf("%+v", nav)
	}
}
