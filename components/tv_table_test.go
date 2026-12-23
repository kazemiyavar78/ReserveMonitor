package components

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"reservetimeWeek/handler"
)

// در هر دو حالت، هر پزشک باید یک بار و زیر ستون خودش بیاید و خانه پر نباید خط تیره داشته باشد.
func TestTvTableColumnModes(t *testing.T) {
	const date = "1405/10/03"
	shift := buildScheduleRows([]handler.ReserveModel{{ReserveDate: date}})[0].ShiftPart

	for _, mode := range []string{handler.DisplayModeSpecialty, handler.DisplayModeDepartment} {
		settings := handler.DefaultDisplaySettings()
		settings.DisplayMode = mode
		reserves, columns := handler.ArrangeColumns([]handler.ReserveModel{
			{DoctorFullName: "DoctorA", Speciality: "قلب", SectionCode: 5, SectionName: "فوق تخصصی", ReserveDate: date, ShiftName: shift},
			{DoctorFullName: "DoctorB", Speciality: "داخلی", SectionCode: 2, SectionName: "تخصصی", ReserveDate: date, ShiftName: shift},
		}, settings)

		var buf bytes.Buffer
		if err := tvTable(reserves, columns, date, settings).Render(context.Background(), &buf); err != nil {
			t.Fatal(err)
		}
		html := buf.String()
		for _, name := range []string{"DoctorA", "DoctorB"} {
			if got := strings.Count(html, ">"+name+"<"); got != 1 {
				t.Errorf("%s: %s appears %d times", mode, name, got)
			}
		}
		// دو ستون و یک سطر صبح: هر ستون یک پزشک دارد، پس خانه خالی نداریم.
		if strings.Contains(html, ">-</div>") {
			t.Errorf("%s: filled cell also rendered as empty", mode)
		}
	}
}
