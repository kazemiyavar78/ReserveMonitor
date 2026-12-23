// اتصال مستقیم به SQL Server با درایور mssql؛ مقادیر پیش‌فرض در ثابت‌ها (در عمل از GetConfig استفاده می‌شود).
package database

import (
	"database/sql"

	_ "github.com/denisenkom/go-mssqldb"
)

// ثابت‌های پیش‌فرض اتصال (در صورت استفاده مستقیم؛ معمولاً GetConfig مقدار نهایی را می‌سازد)
const (
	// Server = "192.168.1.5"
	Server = "192.168.5.5"
	// Server   = "172.16.1.3"
	User     = "sa"
	// Password = "AAAaaa."
	Password = "ShoridehCms14@4"
	// Database = "tpcms1402"
	Database = "tpcmsx1"
	Port     = 1433
	// ClinicName = "بقیه الله"
)

// Connect با کد درمانگاه clinicCode رشته اتصال را از GetConfig می‌گیرد و sql.DB برمی‌گرداند.
func Connect(clinicCode int ,ClinicName *string) (*sql.DB, error) {
	

	_, connString, _ := GetConfig(clinicCode, ClinicName)
	db, err := sql.Open("mssql", connString)
	if err != nil {
		return nil, err
	}
	
	return db, nil
}
