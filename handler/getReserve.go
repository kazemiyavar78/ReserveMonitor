// بسته handler: خواندن رزروهای هفتگی از دیتابیس و ذخیره تنظیمات نمایش TV به‌ازای IP.
package handler

import (
	"database/sql"
	"fmt"
	"log"
	"sort"
	"strconv"
	"strings"
	"time"

	ptime "github.com/yaa110/go-persian-calendar"
)

// ReserveModel یک ردیف نوبت/رزرو برای نمایش در جدول است.
type ReserveModel struct {
	DoctorFullName  string // نام کامل پزشک
	ReserveCount    int    // تعداد رزروها
	ReserveMaxCount int    // تعداد حداکثر رزروها
	ReserveDate     string // تاریخ رزرو (شمسی از دیتابیس)
	ReserveTime     string // ساعت رزرو
	Speciality      string // عنوان تخصص
	ShiftName       string // برچسب شیفت ترکیبی (مثلاً «شنبه صبح») برای تطبیق با ردیف جدول
	VisitTime       int    // مدت زمان هر نوبت
	OutTime         string // زمان خروج پزشک

}

// AfternoonShiftFrom مرز دو شیفت است: قبل از آن «صبح» و از آن به بعد «عصر».
const AfternoonShiftFrom = "14:00"

// GetReserve از دیتابیس رزروهای هفته را می‌خواند، شیفت را از روی ساعت تشخیص می‌دهد و لیست مرتب‌شده برمی‌گرداند.
// ورودی: اتصال sql.DB. خروجی: اسلایس رزروها، نقشه نام شیفت‌ها (در حال حاضر برای سازگاری API)، خطا.
func GetReserve(db *sql.DB) ([]ReserveModel, map[string][]string, error) {
	var weeklyDate = returnWeeklyDate()
	var shiftsNames = make(map[string][]string)

	rows, err := db.Query(`
			SELECT
				CONCAT(ps.user_name , ' ' , ps.user_famil) as doctor_full_name,
				ts.sharh as speciality,
				res_dt,
				res_tm ,
				rv.rnobat as reserve_max_count,
				(SELECT COUNT(*) FROM reserve WHERE cpez = rv.cpez AND res_dt = rv.res_dt  AND pvaz <>1) as reserve_count,
				(select ISNULL(visit_tm ,  0) from personel where user_code=rv.cpez) as visit_tm
			FROM 
				reserve rv
			INNER JOIN personel ps ON  ps.user_code = rv.cpez
			INNER JOIN takhasos ts ON ts.tcode = ps.takhasos
			WHERE
				rv.pvaz=1 AND rv.res_dt BETWEEN @p1 AND @p2
			GROUP by cpez,res_dt,res_tm ,ts.sharh ,ps.user_name ,ps.user_famil, visit_tm ,rnobat
			ORDER BY res_dt,res_tm
	`, weeklyDate[0], weeklyDate[1])
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()

	var reserveList = []ReserveModel{}
	for rows.Next() {
		var reserve ReserveModel
		err := rows.Scan(
			&reserve.DoctorFullName,
			&reserve.Speciality,
			&reserve.ReserveDate,
			&reserve.ReserveTime,
			&reserve.ReserveMaxCount,
			&reserve.ReserveCount,
			&reserve.VisitTime,
		)
		if err != nil {
			log.Printf("یک ردیف نوبت خوانده نشد و کنار گذاشته شد: %v", err)
			continue
		}
		if err := prepareReserve(&reserve); err != nil {
			log.Printf("نوبت %s کنار گذاشته شد: %v", reserve.DoctorFullName, err)
			continue
		}
		shiftsNames[reserve.ShiftName] = []string{reserve.ShiftName, reserve.ReserveDate}
		reserveList = append(reserveList, reserve)
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}

	sortReserves(reserveList)

	return reserveList, shiftsNames, nil
}

// prepareReserve تاریخ و ساعت را اعتبارسنجی و یکدست می‌کند و ساعت پایان و شیفت را پر می‌کند.
// ساعت به شکل HH:MM درمی‌آید تا مقایسه و مرتب‌سازی متنی درست باشد.
func prepareReserve(reserve *ReserveModel) error {
	reserve.Speciality = strings.TrimSpace(reserve.Speciality)
	reserve.ReserveDate = strings.TrimSpace(reserve.ReserveDate)

	if !validShamsiDate(reserve.ReserveDate) {
		return fmt.Errorf("تاریخ نامعتبر %q", reserve.ReserveDate)
	}
	start, err := time.Parse("15:04", strings.TrimSpace(reserve.ReserveTime))
	if err != nil {
		return fmt.Errorf("ساعت نامعتبر %q", reserve.ReserveTime)
	}
	reserve.ReserveTime = start.Format("15:04")
	reserve.OutTime = start.Add(time.Duration(reserve.VisitTime) * time.Minute).Format("15:04")

	shift := "صبح"
	if reserve.ReserveTime >= AfternoonShiftFrom {
		shift = "عصر"
	}
	reserve.ShiftName = returnDayName(reserve.ReserveDate) + " " + shift
	return nil
}

// validShamsiDate شکل yyyy/mm/dd را بررسی می‌کند تا داده خراب باعث توقف رندر جدول نشود.
func validShamsiDate(date string) bool {
	parts := strings.Split(date, "/")
	if len(parts) != 3 {
		return false
	}
	year, errY := strconv.Atoi(parts[0])
	month, errM := strconv.Atoi(parts[1])
	day, errD := strconv.Atoi(parts[2])
	return errY == nil && errM == nil && errD == nil && year > 0 && month >= 1 && month <= 12 && day >= 1 && day <= 31
}

// sortReserves بر اساس تاریخ، تخصص، ساعت و نام پزشک مرتب می‌کند.
func sortReserves(list []ReserveModel) {
	sort.SliceStable(list, func(i, j int) bool {
		a, b := list[i], list[j]
		if a.ReserveDate != b.ReserveDate {
			return a.ReserveDate < b.ReserveDate
		}
		if a.Speciality != b.Speciality {
			return a.Speciality < b.Speciality
		}
		if a.ReserveTime != b.ReserveTime {
			return a.ReserveTime < b.ReserveTime
		}
		return a.DoctorFullName < b.DoctorFullName
	})
}

// returnWeeklyDate بازه تاریخ شمسی فیلتر SQL را برمی‌گرداند [شروع، پایان].
func returnWeeklyDate() []string {
	var Now = ptime.Now()
	// var FirstWeekDay = Now.FirstWeekDay().Format("yyyy/MM/dd")
	var FirstWeekDay = Now.Format("yyyy/MM/dd")
	// FirstWeekDay = "1402/01/01"
	// var LastWeekDay = Now.LastWeekday().Format("yyyy/MM/dd")
	//add 7 days
	var LastWeekDay = Now.Add(7 * 24 * time.Hour).Format("yyyy/MM/dd")
	//  LastWeekDay = "1402/01/07"

	var date = []string{FirstWeekDay, LastWeekDay}
	return date
}

// returnDayName تاریخ شمسی yyyy/mm/dd را به نام فارسی weekday تبدیل می‌کند.
func returnDayName(dateShamsi string) string {
	var date = strings.Split(dateShamsi, "/")
	var year = date[0]
	var month = date[1]
	var day = date[2]

	yearInt, _ := strconv.Atoi(year)
	monthInt, _ := strconv.Atoi(month)
	dayInt, _ := strconv.Atoi(day)

	var pt ptime.Time = ptime.Date(yearInt, ptime.Month(monthInt), dayInt, 0, 0, 0, 0, ptime.Iran())

	return pt.Weekday().String()
}
