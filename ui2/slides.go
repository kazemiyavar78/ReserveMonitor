// Package ui2 نسخه دوم ظاهر نمایشگر است: هر صفحه یک شیفت و هر تخصص (یا بخش) یک کادر.
package ui2

import (
	"slices"
	"sort"
	"strconv"
	"strings"

	"reservetimeWeek/handler"
)

// ابعاد صحنه ۱۹۲۰×۱۰۸۰ است و مرورگر آن را به اندازه تلویزیون مقیاس می‌دهد؛ پس چیدمان اینجا حساب می‌شود.
const (
	columnHeight = 1080 - 96 - 96 - 64 - 32 // سربرگ، نوار هفته، پایین‌نویس و حاشیه
	columnCount  = 4
	departSub    = 24 // ارتفاع خط تخصص در حالت بخش
	paged        = 2  // اندازه‌ای که وقتی شیفت در یک صفحه جا نشود استفاده می‌شود
)

// Size اندازه‌های یک صفحه به پیکسل.
type Size struct{ Row, Head, Gap, Name, Time, Title int }

var sizes = []Size{
	{62, 56, 16, 27, 22, 27},
	{54, 50, 12, 25, 21, 25},
	{46, 44, 10, 23, 19, 22},
	{40, 38, 8, 21, 17, 20},
}

// Doctor یک سطر کادر.
type Doctor struct {
	Name, Sub, Time string
	Level           string // "", "warn" (رو به تکمیل), "full"
}

// Block کادر یک تخصص یا بخش.
type Block struct {
	Title     string
	Continued bool
	Doctors   []Doctor
}

// Slide یک صفحه چرخش.
type Slide struct {
	Heading     string
	Key         string // شناسه شیفت در نوار هفته
	Label       string // عنوان کوتاه برای «بعدی»
	Today       bool
	Part, Parts int
	Size        Size
	Columns     [][]Block
}

var months = []string{"فروردین", "اردیبهشت", "خرداد", "تیر", "مرداد", "شهریور", "مهر", "آبان", "آذر", "دی", "بهمن", "اسفند"}

// Digits ارقام لاتین را فارسی می‌کند.
func Digits(s string) string {
	return strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return '۰' + (r - '0')
		}
		return r
	}, s)
}

func dateLabel(date string) string {
	p := strings.Split(date, "/")
	if len(p) != 3 {
		return Digits(date)
	}
	month, _ := strconv.Atoi(p[1])
	day, _ := strconv.Atoi(p[2])
	if month < 1 || month > 12 {
		return Digits(date)
	}
	return Digits(strconv.Itoa(day)) + " " + months[month-1]
}

// NavShift یک شیفت در نوار هفته؛ Key خالی یعنی برنامه‌ای برای نمایش ندارد.
type NavShift struct{ Name, Key string }

// NavDay یک روز در نوار هفته.
type NavDay struct {
	Name, Date string
	Today      bool
	Shifts     [2]NavShift
}

// BuildNav روزهای نوار بالای صفحه را از روی صفحه‌ها می‌سازد.
func BuildNav(slides []Slide) []NavDay {
	days := []NavDay{}
	index := map[string]int{}
	for _, s := range slides {
		date, shift, _ := strings.Cut(s.Key, "|")
		i, ok := index[date]
		if !ok {
			i = len(days)
			index[date] = i
			name, _, _ := strings.Cut(s.Label, " ")
			days = append(days, NavDay{Name: name, Date: dateLabel(date), Today: s.Today, Shifts: [2]NavShift{{Name: "صبح"}, {Name: "عصر"}}})
		}
		n := 0
		if shift == "1" {
			n = 1
		}
		days[i].Shifts[n].Key = s.Key
	}
	return days
}

type shiftKey struct {
	date      string
	afternoon bool
}

// BuildSlides صفحه‌ها را به ترتیب تاریخ و شیفت می‌سازد. reserves باید خروجی handler.ArrangeColumns باشد.
// today تاریخ شمسی امروز و now ساعت فعلی به شکل HH:MM است.
func BuildSlides(reserves []handler.ReserveModel, s handler.DisplaySettings, today, now string) []Slide {
	byDepartment := s.DisplayMode == handler.DisplayModeDepartment
	hidden := map[string]bool{}
	for _, name := range s.HiddenSpecialties {
		hidden[handler.NormalizeName(name)] = true
	}

	groups := map[shiftKey][]handler.ReserveModel{}
	days := map[shiftKey]string{}
	for _, r := range reserves {
		if r.ReserveDate < today || hidden[handler.NormalizeName(r.Speciality)] {
			continue
		}
		key := shiftKey{r.ReserveDate, r.ReserveTime >= handler.AfternoonShiftFrom}
		groups[key] = append(groups[key], r)
		day, _, _ := strings.Cut(r.ShiftName, " ")
		days[key] = day
	}

	keys := make([]shiftKey, 0, len(groups))
	for k := range groups {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].date != keys[j].date {
			return keys[i].date < keys[j].date
		}
		return !keys[i].afternoon && keys[j].afternoon
	})
	// شیفت صبح امروز بعد از ظهر دیگر نشان داده نمی‌شود، مگر چیز دیگری نمانده باشد.
	keys = keep(keys, func(k shiftKey) bool {
		return !(k.date == today && !k.afternoon && now >= handler.AfternoonShiftFrom)
	})
	if s.TodayColumnsOnly {
		keys = keep(keys, func(k shiftKey) bool { return k.date == today })
	}

	slides := []Slide{}
	for _, key := range keys {
		shift, order := "صبح", "0"
		if key.afternoon {
			shift, order = "عصر", "1"
		}
		heading := days[key] + " " + dateLabel(key.date) + " · شیفت " + shift
		blocks := makeBlocks(groups[key], byDepartment, s.HideReserveStats)
		size, columns := fit(blocks, byDepartment)
		parts := (len(columns) + columnCount - 1) / columnCount
		for part := 0; part < parts; part++ {
			slides = append(slides, Slide{
				Heading: heading,
				Key:     key.date + "|" + order,
				Label:   days[key] + " " + dateLabel(key.date) + " · " + shift,
				Today:   key.date == today,
				Part:    part + 1,
				Parts:   parts,
				Size:    size,
				Columns: columns[part*columnCount : min((part+1)*columnCount, len(columns))],
			})
		}
	}
	return slides
}

// keep کلیدهای قبول‌شده را برمی‌گرداند؛ اگر هیچ‌کدام قبول نشوند همان فهرست ورودی می‌ماند.
func keep(keys []shiftKey, ok func(shiftKey) bool) []shiftKey {
	out := []shiftKey{}
	for _, k := range keys {
		if ok(k) {
			out = append(out, k)
		}
	}
	if len(out) == 0 {
		return keys
	}
	return out
}

func makeBlocks(reserves []handler.ReserveModel, byDepartment, hideStatus bool) []Block {
	index := map[string]int{}
	blocks := []Block{}
	codes := []int{}
	for _, r := range reserves {
		i, ok := index[r.Column]
		if !ok {
			i = len(blocks)
			index[r.Column] = i
			blocks = append(blocks, Block{Title: r.Column})
			codes = append(codes, r.SectionCode)
		}
		d := Doctor{Name: r.DoctorFullName, Time: Digits(r.ReserveTime)}
		if r.OutTime != "" && r.OutTime != r.ReserveTime {
			d.Time += "–" + Digits(r.OutTime)
		}
		if byDepartment {
			d.Sub = r.Speciality
		}
		if !hideStatus {
			switch left := r.ReserveMaxCount - r.ReserveCount; {
			case left <= 0:
				d.Level = "full"
			case left <= 2:
				d.Level = "warn"
			}
		}
		blocks[i].Doctors = append(blocks[i].Doctors, d)
	}
	order := make([]int, len(blocks))
	for i := range order {
		order[i] = i
	}
	slices.SortStableFunc(order, func(a, b int) int {
		if byDepartment && codes[a] != codes[b] {
			return codes[a] - codes[b]
		}
		return strings.Compare(blocks[a].Title, blocks[b].Title)
	})
	sorted := make([]Block, len(blocks))
	for i, o := range order {
		sorted[i] = blocks[o]
	}
	return sorted
}

// fit بزرگ‌ترین اندازه‌ای را انتخاب می‌کند که کل شیفت در یک صفحه جا شود.
func fit(blocks []Block, byDepartment bool) (Size, [][]Block) {
	for _, size := range sizes {
		if byDepartment {
			size.Row += departSub
		}
		if columns := pack(blocks, size); len(columns) <= columnCount {
			return size, columns
		}
	}
	size := sizes[paged]
	if byDepartment {
		size.Row += departSub
	}
	return size, pack(blocks, size)
}

// pack کادرها را پشت سر هم در ستون‌ها می‌چیند؛ کادر بلندتر از یک ستون تکه می‌شود.
func pack(blocks []Block, size Size) [][]Block {
	perColumn := (columnHeight - size.Head) / size.Row
	columns := [][]Block{{}}
	used := 0
	for _, b := range blocks {
		rest := b.Doctors
		continued := false
		for len(rest) > 0 {
			n := min(len(rest), perColumn)
			need := size.Head + n*size.Row
			if used > 0 && used+need > columnHeight {
				columns = append(columns, []Block{})
				used = 0
			}
			columns[len(columns)-1] = append(columns[len(columns)-1], Block{Title: b.Title, Continued: continued, Doctors: rest[:n]})
			used += need + size.Gap
			rest = rest[n:]
			continued = true
		}
	}
	return columns
}
