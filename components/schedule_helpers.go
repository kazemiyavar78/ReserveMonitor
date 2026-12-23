package components

import (
	"reservetimeWeek/handler"
	"sort"
	"strconv"
	"strings"

	ptime "github.com/yaa110/go-persian-calendar"
)

// ScheduleRow یک سطر نمایش در جدول است: تاریخ و فقط برچسب «صبح» یا «عصر» (برای تطبیق با پسوند ShiftName).
type ScheduleRow struct {
	Date      string // تاریخ شمسی
	ShiftPart string // «صبح» یا «عصر»
	NameDay   string // نام روز هفته
}

// buildScheduleRows از روی رزروها تاریخ‌های یکتا را استخراج می‌کند و برای هر تاریخ دو سطر صبح و عصر می‌سازد.
func buildScheduleRows(reserves []handler.ReserveModel) []ScheduleRow {
	datesSeen := map[string]bool{}
	dates := []string{}
	for _, reserve := range reserves {
		if !datesSeen[reserve.ReserveDate] {
			datesSeen[reserve.ReserveDate] = true
			dates = append(dates, reserve.ReserveDate)
		}
	}
	sort.Strings(dates)

	rows := make([]ScheduleRow, 0, len(dates)*2)
	for _, date := range dates {
		// فقط «صبح»/«عصر»؛ در handler شیفت به صورت «نام‌روز صبح» است و HasSuffix با «صبح»/«عصر» جور می‌شود
		var dateTime = strings.Split(date, "/")
		var year = dateTime[0]
		var month = dateTime[1]
		var day = dateTime[2]
		var yearInt, _ = strconv.Atoi(year)
		var monthInt, _ = strconv.Atoi(month)
		var dayInt, _ = strconv.Atoi(day)
		var dateTimePtime = ptime.Date(yearInt, ptime.Month(monthInt), dayInt, 0, 0, 0, 0, ptime.Iran())

		rows = append(rows, ScheduleRow{Date: date, ShiftPart: dateTimePtime.Weekday().String() + " صبح", NameDay: dateTimePtime.Weekday().String()})
		rows = append(rows, ScheduleRow{Date: date, ShiftPart: dateTimePtime.Weekday().String() + " عصر", NameDay: dateTimePtime.Weekday().String()})
	}
	return rows
}

// isReserveInShift اگر reserve.ShiftName با shiftPart تمام شود true است (مثلاً پسوند «صبح»).
func isReserveInShift(reserve handler.ReserveModel, shiftPart string) bool {
	return strings.HasSuffix(reserve.ShiftName, shiftPart)
}

// hasReserveForCell اگر برای آن تخصص، تاریخ و شیفت حداقل یک پزشک باشد true برمی‌گرداند.
func hasReserveForCell(reserves []handler.ReserveModel, speciality, date, shiftPart string) bool {
	for _, reserve := range reserves {
		if reserve.Speciality == speciality && reserve.ReserveDate == date && isReserveInShift(reserve, shiftPart) {
			return true
		}
	}
	return false
}

// hasReserveForShiftRow بررسی می‌کند آیا برای ترکیب تاریخ و شیفت، حداقل یک نوبت در هر تخصصی وجود دارد یا خیر.
// ورودی: لیست رزروها، تاریخ و شیفت. خروجی: اگر حداقل یک نوبت وجود داشته باشد true.
func hasReserveForShiftRow(reserves []handler.ReserveModel, date, shiftPart string) bool {
	for _, reserve := range reserves {
		if reserve.ReserveDate == date && isReserveInShift(reserve, shiftPart) {
			return true
		}
	}
	return false
}

// reserveRemainingSlots تعداد نوبت‌های باقی‌مانده را بر اساس رزروهای فعلی و ظرفیت کل محاسبه می‌کند.
// ورودی: یک ReserveModel. خروجی: عدد نوبت باقی‌مانده (حداقل 0).
func reserveRemainingSlots(reserve handler.ReserveModel) int {
	remaining := reserve.ReserveMaxCount - reserve.ReserveCount
	if remaining < 0 {
		return 0
	}
	return remaining
}

// reserveRemainingToneClass کلاس رنگی مناسب را بر اساس وضعیت ظرفیت نوبت برمی‌گرداند.
// ورودی: یک ReserveModel. خروجی: کلاس Tailwind برای رنگ پس‌زمینه/حاشیه کارت.
func reserveRemainingToneClass(reserve handler.ReserveModel) string {
	remaining := reserveRemainingSlots(reserve)
	if reserve.ReserveMaxCount <= 0 || remaining == 0 {
		return "bg-rose-50 border-rose-200"
	}

	load := float64(reserve.ReserveCount) / float64(reserve.ReserveMaxCount)
	if load >= 0.8 {
		return "bg-amber-50 border-amber-200"
	}
	return "bg-emerald-50 border-emerald-200"
}
