package components

import "reservetimeWeek/handler"

// PageExtras داده‌های صفحه که به تنظیمات ذخیره‌شده وابسته نیست.
type PageExtras struct {
	AllColumns []string // همه ستون‌ها، برای انتخاب گروه دوم
	ImageURL   string   // خالی یعنی تصویری آپلود نشده
	IsAdmin    bool     // اجازه آپلود و حذف تصویر
}

// reserveTimeLabel shows only the start time when the end time is unknown (equal to start).
func reserveTimeLabel(r handler.ReserveModel) string {
	if r.OutTime == "" || r.OutTime == r.ReserveTime {
		return r.ReserveTime
	}
	return r.ReserveTime + " - " + r.OutTime
}

// reserveCardClass receives one reserve model and returns the full card class string.
// Input: r reserve row data. Output: Tailwind class list for doctor card container.
func reserveCardClass(r handler.ReserveModel) string {
	className := "rounded p-0.5 mb-0.5 border " + reserveRemainingToneClass(r)
	if r.ReserveCount >= r.ReserveMaxCount {
		className += " tv-reserve-finished"
	}
	return className
}

// remainingBadgeClass receives one reserve model and returns the remaining-capacity badge classes.
// Input: r reserve row data. Output: Tailwind class list for remaining-slots badge.
func remainingBadgeClass(r handler.ReserveModel) string {
	slots := reserveRemainingSlots(r)
	if slots == 0 {
		return "px-1 py-0.5 rounded border font-bold bg-rose-100 border-rose-200 text-rose-700"
	}
	if slots <= 2 {
		return "px-1 py-0.5 rounded border font-bold bg-amber-100 border-amber-200 text-amber-700"
	}
	return "px-1 py-0.5 rounded border font-bold bg-emerald-100 border-emerald-200 text-emerald-700"
}

// reserveStatsClass builds the stats block classes based on visibility setting.
// Input: hideStats indicates whether stats should be hidden. Output: class string for stats row.
func reserveStatsClass(hideStats bool) string {
	className := "tv-reserve-stats mt-0.5 flex items-center justify-center gap-0.5 text-[9px] md:text-[10px]"
	if hideStats {
		className += " hidden"
	}
	return className
}

// shiftPillClass returns the shift badge classes for morning/evening rows.
// Input: shiftPart contains shift label. Output: class string for shift pill.
func shiftPillClass(shiftPart string) string {
	className := "mt-1 inline-block text-[10px] md:text-[11px] px-1.5 py-0.5 rounded"
	if shiftPart == "صبح" {
		return className + " bg-cyan-100 text-cyan-800"
	}
	return className + " bg-emerald-100 text-emerald-800"
}
