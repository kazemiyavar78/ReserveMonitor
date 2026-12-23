package handler

import (
	"database/sql"
	"fmt"
	"log"
	"slices"
	"sort"
	"strings"
)

// حالت‌های نمایش ستون‌های جدول.
const (
	DisplayModeSpecialty  = "specialty"
	DisplayModeDepartment = "department"
)

// sectionsQuery نام بخش‌ها را می‌خواند (کد بخش در reserve.cbakhsh است).
const sectionsQuery = "SELECT code, sharh FROM bakhsh"

// loadSections کد و نام بخش‌ها را می‌خواند. اگر خوانده نشود، جدول با برچسب «بخش N» نمایش داده می‌شود.
func loadSections(db *sql.DB) map[int]string {
	sections := map[int]string{}
	rows, err := db.Query(sectionsQuery)
	if err != nil {
		log.Printf("خواندن نام بخش‌ها ناموفق بود: %v", err)
		return sections
	}
	defer rows.Close()
	for rows.Next() {
		var code int
		var name sql.NullString
		if err := rows.Scan(&code, &name); err != nil {
			log.Printf("یک بخش خوانده نشد: %v", err)
			continue
		}
		sections[code] = strings.TrimSpace(name.String)
	}
	if err := rows.Err(); err != nil {
		log.Printf("خواندن نام بخش‌ها کامل نشد: %v", err)
	}
	return sections
}

func sectionName(sections map[int]string, code int) string {
	if name := sections[code]; name != "" {
		return name
	}
	if code == 0 {
		return "سایر"
	}
	return fmt.Sprintf("بخش %d", code)
}

// ArrangeColumns ستون هر نوبت را بر اساس حالت نمایش تعیین می‌کند و نوبت‌ها و ستون‌ها را مرتب برمی‌گرداند.
// ستون تخصص‌ها به ترتیب نام و ستون بخش‌ها به ترتیب کد بخش است.
// در حالت بخش، تخصص‌های پنهان همین‌جا حذف می‌شوند چون ستون جداگانه‌ای برای مخفی کردن ندارند.
func ArrangeColumns(reserves []ReserveModel, s DisplaySettings) ([]ReserveModel, []string) {
	byDepartment := s.DisplayMode == DisplayModeDepartment

	hidden := map[string]bool{}
	for _, name := range s.HiddenSpecialties {
		hidden[normalizeName(name)] = true
	}

	list := make([]ReserveModel, 0, len(reserves))
	code := map[string]int{}
	columns := []string{}
	for _, r := range reserves {
		r.Column = r.Speciality
		if byDepartment {
			if hidden[normalizeName(r.Speciality)] {
				continue
			}
			r.Column = r.SectionName
		}
		if !slices.Contains(columns, r.Column) {
			columns = append(columns, r.Column)
			code[r.Column] = r.SectionCode
		}
		list = append(list, r)
	}

	sort.Slice(columns, func(i, j int) bool {
		a, b := columns[i], columns[j]
		if byDepartment && code[a] != code[b] {
			return code[a] < code[b]
		}
		return a < b
	})
	sortReserves(list)
	return list, columns
}

// sortReserves بر اساس تاریخ، ستون، ساعت و نام پزشک مرتب می‌کند.
func sortReserves(list []ReserveModel) {
	sort.SliceStable(list, func(i, j int) bool {
		a, b := list[i], list[j]
		if a.ReserveDate != b.ReserveDate {
			return a.ReserveDate < b.ReserveDate
		}
		if a.Column != b.Column {
			return a.Column < b.Column
		}
		if a.ReserveTime != b.ReserveTime {
			return a.ReserveTime < b.ReserveTime
		}
		return a.DoctorFullName < b.DoctorFullName
	})
}

// NormalizeName همان normalizeName برای بسته‌های دیگر است.
func NormalizeName(s string) string { return normalizeName(s) }

// normalizeName تفاوت ی و ک عربی و فارسی و فاصله‌ها را برای مقایسه نام تخصص حذف می‌کند.
func normalizeName(s string) string {
	s = strings.NewReplacer("ي", "ی", "ك", "ک", "\u200c", " ", "\u200d", " ").Replace(s)
	return strings.Join(strings.Fields(s), " ")
}

// TodayColumns فقط ستون‌هایی را نگه می‌دارد که در تاریخ today نوبت دارند.
// اگر امروز هیچ نوبتی نباشد همه چیز برمی‌گردد تا تلویزیون خالی نماند.
func TodayColumns(reserves []ReserveModel, columns []string, today string) ([]ReserveModel, []string) {
	active := map[string]bool{}
	for _, r := range reserves {
		if r.ReserveDate == today {
			active[r.Column] = true
		}
	}
	if len(active) == 0 {
		return reserves, columns
	}
	list := make([]ReserveModel, 0, len(reserves))
	for _, r := range reserves {
		if active[r.Column] {
			list = append(list, r)
		}
	}
	kept := make([]string, 0, len(active))
	for _, column := range columns {
		if active[column] {
			kept = append(kept, column)
		}
	}
	return list, kept
}
