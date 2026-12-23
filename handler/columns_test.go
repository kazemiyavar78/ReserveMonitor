package handler

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestArrangeColumnsDepartment(t *testing.T) {
	in := []ReserveModel{
		{DoctorFullName: "b", Speciality: "داخلي", SectionCode: 5, SectionName: "فوق", ReserveDate: "1405/09/18", ReserveTime: "08:00"},
		{DoctorFullName: "c", Speciality: "قلب", SectionCode: 2, SectionName: "تخصصی", ReserveDate: "1405/09/18", ReserveTime: "10:30"},
		{DoctorFullName: "a", Speciality: "داخلي", SectionCode: 2, SectionName: "تخصصی", ReserveDate: "1405/09/18", ReserveTime: "09:00"},
		{DoctorFullName: "x", Speciality: "پوست", SectionCode: 2, SectionName: "تخصصی", ReserveDate: "1405/09/18", ReserveTime: "07:00"},
	}
	list, cols := ArrangeColumns(in, DisplaySettings{DisplayMode: DisplayModeDepartment, HiddenSpecialties: []string{"پوست"}})
	if !slices.Equal(cols, []string{"تخصصی", "فوق"}) {
		t.Fatalf("columns = %v", cols)
	}
	got := ""
	for _, r := range list {
		got += r.DoctorFullName
	}
	if got != "acb" {
		t.Errorf("order = %s", got)
	}
}

func TestSettingsStore(t *testing.T) {
	dir := t.TempDir()
	legacy := "\ufeff" + `{"10.0.0.1":{"font_scale":1.2,"table_stretch":40,"ticker_interval_seconds":6}}`
	if err := os.WriteFile(filepath.Join(dir, legacySettingsName), []byte(legacy), 0o644); err != nil {
		t.Fatal(err)
	}
	SetCacheDir(dir)
	defer SetCacheDir("cache")

	s := GetDisplaySettingsForIP("10.0.0.1")
	if s.FontScale != 1.2 || s.DisplayMode != DisplayModeSpecialty {
		t.Fatalf("import: %+v", s)
	}
	s.DisplayMode = DisplayModeDepartment
	if _, err := SaveDisplaySettingsForIP("10.0.0.1", s); err != nil {
		t.Fatal(err)
	}
	SetCacheDir(dir) // مثل ری‌استارت
	if got := GetDisplaySettingsForIP("10.0.0.1"); got.DisplayMode != DisplayModeDepartment {
		t.Errorf("not persisted: %+v", got)
	}
	if n := len(GetIPSettings()); n != 1 {
		t.Errorf("count = %d", n)
	}
}

func TestTodayColumns(t *testing.T) {
	reserves := []ReserveModel{
		{Column: "a", ReserveDate: "1405/10/03"},
		{Column: "b", ReserveDate: "1405/10/04"},
		{Column: "a", ReserveDate: "1405/10/04"},
	}
	list, columns := TodayColumns(reserves, []string{"a", "b"}, "1405/10/03")
	if len(list) != 2 || len(columns) != 1 || columns[0] != "a" {
		t.Fatalf("got %v %v", list, columns)
	}
	if list, columns = TodayColumns(reserves, []string{"a", "b"}, "1405/10/09"); len(list) != 3 || len(columns) != 2 {
		t.Fatalf("no reservation today must keep everything, got %v %v", list, columns)
	}
}
