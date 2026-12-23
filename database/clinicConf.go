// تنظیمات اتصال SQL Server و اطلاعات هر درمانگاه بر اساس کد clinic؛ فایل clinicConf.
package database

import (
	"database/sql"
	"fmt"
)

// GetConfig ورودی: کد درمانگاه و اشاره‌گر به نام نمایشی. خروجی: نام کوتاه مرکز، رشته اتصال، رشته ترکیبی آدرس/پشتیبان.
func GetConfig(clinicCode int, ClinicNames *string) (string, string, string) {
	var clinicx_name string
	var clinic_name string
	var clinic_addr string
	var clinic_lname string
	var cms_client_server string
	var cms_backup string
	var server_name, database_name, sql_user, sql_pass string
	sql_user = "sa"
	sql_pass = "AAAaaa."

	// هر case مربوط به یک درمانگاه/مشتری؛ مقادیر سرور و نام دیتابیس اینجا تنظیم می‌شود.
	switch clinicCode {
	case 0:
		clinicx_name = `درمانگاه شبانه روزي شهيد شوريده`
		clinic_name = `درمانگاه شبانه روزي شهيد شوريده`
		clinic_addr = `آدرس مشهد ميدان جانباز`
		clinic_lname = `آزمايشگاه تشخيص طبي درمانگاه شهيد شوريده`
		cms_client_server = `\\192.168.1.10\c\cms_client`
		cms_backup = `\\192.168.1.10\c\backup`
	case 1:
		clinicx_name = `درمانگاه شبانه روزي طب پرداز شرق ایرانیان`
		cms_client_server = `\\192.168.1.10\c\cms_client`
		cms_backup = `\\192.168.1.10\c\backup`
		server_name = `192.168.1.5`
		database_name = `valiasrcms`
	case 2:
		clinicx_name = "درمانگاه شبانه روزي بقيه الله (عج)"
		clinic_name = "درمانگاه بقيه ا..."
		clinic_lname = "آزمايشگاه تشخيص طبي درمانگاه بقيه ا..."
		clinic_addr = "آدرس چهارراه فرامرز-نبش رسالت"
		server_name = "172.18.218.68"
		database_name = ""
	case 3:
		clinicx_name = `درمانگاه شبانه روزي شهيد رجايي`
		clinic_name = `درمانگاه شهيد رجايي`
		clinic_addr = `آدرس خيابان نخريسي کوچه چمن`
		clinic_lname = `آزمايشگاه تشخيص طبي درمانگاه شهيدرجايي`
		server_name = `server-pc`
		database_name = `rajaei`
		sql_user = `sa`
		sql_pass = `AAAaaa.`
	case 4:
		clinicx_name = `درمانگاه شبانه روزي عبدالمطلب`
		clinic_name = `درمانگاه عبدالمطلب`
		clinic_addr = `آدرس چهارراه عبدالمطلب`
		clinic_lname = `آزمايشگاه تشخيص طبي درمانگاه عبدالمطلب`
		server_name = `windows-vph1d12`
		database_name = `tpcms1402`
		sql_user = `sa`
		sql_pass = `AAAaaa.`
		cms_client_server = `\\windows-vph1d12\e\cms_client`
	case 5:
		clinicx_name = `درمانگاه شبانه روزي ايثارگران 2`
		clinic_name = `درمانگاه ايثارگران 2`
		server_name = `AHVAZ`
		database_name = `eisar2`
		sql_user = `sa`
		sql_pass = `AAAaaa.`
		cms_client_server = `\\ahvaz\e\cms_client`
	case 6:
		clinicx_name = `کلينيک دندانپزشکي سلامت`
		clinic_name = `کلينيک دندانپزشکي سلامت`
		clinic_addr = `آدرس مشهد`
		clinic_lname = `کلينيک دندانپزشکي سلامت`
		server_name = `paziresh-pc`
		database_name = `tpcmsx2`
		sql_user = `sa`
		sql_pass = `AAAaaa.`
		cms_client_server = `\\paziresh-pc\e\cms_client`
	case 7:
		clinicx_name = `مطب دکتر حسن زاده`
		clinic_name = `مطب دکتر حسن زاده`
		server_name = `TPCMS0007`
		database_name = `TPCMS`
		cms_client_server = `\\TPCMS0007\c\cms_client`
	case 8:
		clinic_name = `درمانگاه شبانه روزي باران`
		server_name = `baran-pc\tebpardaz`
		database_name = `tpcms1`
		sql_user = `sa`
		sql_pass = `AAAaaa.`
		cms_client_server = `\\baran-pc\e\cms_client`
	case 9:
		clinic_name = `درمانگاه شبانه روزي شهيد دکتر چمران`
		clinicx_name = `درمانگاه شهيد دکتر چمران`
		clinic_addr = `آدرس بلوار معلم مقابل پمپ بنزين تلفن 6065157`
		clinic_lname = `آزمايشگاه تشخيص طبي درمانگاه شهيد چمران`
		server_name = `192.163.64.2\mssqlserver2016`
		database_name = `tpcms1`
		cms_client_server = `\\192.163.64.2\cms_client`
		sql_user = `sa`
		sql_pass = `AAAaaa.`
	case 10:
		clinic_name = `درمانگاه شبانه روزي فجر(ايثارگران)`
		clinicx_name = `درمانگاه فجر(ايثارگران)`
		clinic_addr = `آدرس بلوار طبرسي چهارراه گاز شرقي تلفن 32724200`
		clinic_lname = `آزمايشگاه تشخيص طبي فجر`
		server_name = `10.11.20.1`
		database_name = `tpcms1`
		sql_user = `sa`
		sql_pass = `AAAaaa.`
		cms_client_server = `\\10.11.20.1\cms_client`
	case 11:
		clinicx_name = `درمانگاه پادگاني شهداي سرباز شهيد کاوه`
		clinic_name = `درمانگاه پادگاني شهداي سرباز شهيد کاوه`
		clinic_addr = `آدرس بلوار وکيل آباد پادگان شهيد کاوه`
		clinic_lname = `آزمايشگاه تشخيص طبي درمانگاه پادگاني شهداي سرباز شهيد کاوه`
		server_name = `10.11.12.11`
		database_name = `tpcmsx1`
		sql_user = `sa`
		sql_pass = `AAAaaa.`
		cms_client_server = `\\10.11.12.11\e\cms_client`
	case 12:
		clinicx_name = "درمانگاه نبی اکرم (ص)"
		clinic_name = `درمانگاه نبي اکرم`
		clinic_addr = `آدرس چهارراه پست روبروي مخابرات`
		clinic_lname = `آزمايشگاه درمانگاه نبي اکرم (ص)`
		server_name = `server`
		database_name = `tpcms97`
		sql_user = `sa`
		sql_pass = `AAAaaa.`
		cms_client_server = `\\server\d\cms_client`
	case 13:
		clinicx_name = `درمانگاه پادگاني لشکر 5 نصر`
		clinic_name = `درمانگاه پادگاني لشکر 5 نصر`
		clinic_addr = `آدرس ابتداي جاده نيشابور پادگان قدس`
		clinic_lname = `آزمايشگاه تشخيص طبي درمانگاه پادگاني لشکر 5 نصر`
		server_name = `10.11.33.1\tebpardaz`
		database_name = `valiasrcms`
		sql_user = `sa`
		sql_pass = `AAAaaa.`
		cms_client_server = `\\10.11.33.1\f\cms_client`
	case 14:
		clinicx_name = `درمانگاه شبانه روزي اباعبدا...الحسين(ع)`
		clinic_name = `درمانگاه اباعبدا...الحسين(ع)`
		clinic_addr = `آدرس مشهد چهارراه گاز`
		clinic_lname = `آزمايشگاه تشخيص طبي درمانگاه اباعبدا...الحسين(ع)`
		server_name = `his-new\tebpardaz`
		database_name = `tpcms1`
		cms_client_server = `\\his-new\d\cms_client`
	case 15:
		clinicx_name = `درمانگاه حضرت ابوالضل(ع)`
		clinic_name = `درمانگاه حضرت ابوالفضل`
		clinic_addr = `آدرس تربت حيدريه`
		clinic_lname = `آزمايشگاه تشخيص طبي حضرت ابوالفضل`
		server_name = `server-pc`
		database_name = `tpcms1`
		sql_user = `sa`
		sql_pass = `AAAaaa.`
		cms_client_server = `\\server-pc\d\cms_client`
	case 17:
		clinicx_name = `درمانگاه شبانه روزي حضرت زينب (س)`
		clinic_name = `درمانگاه حضرت زينب (س)`
		clinic_addr = `آدرس بلوارشهيد آويني 33`
		clinic_lname = `آزمايشگاه تشخيص طبي حضرت زينب(س)`
		server_name = `server-pc\tebpardaz`
		database_name = `tpcms1`
		cms_client_server = `\\server-pc\F\cms_client`
	case 18:
		clinicx_name = `درمانگاه موقوفه عبدا... رضوي`
		clinic_name = `درمانگاه موقوفه عبدا... رضوي`
		clinic_addr = `آدرس کيلومتر 5 جاده شانديز- امام رضا 1`
		clinic_lname = `آزمايشگاه تشخيص طبي موقوفه عبدا... رضوي`
		server_name = `paziresh-pc`
		database_name = `tpcmsx1`
		sql_user = `sa`
		sql_pass = `AAAaaa.`
		cms_client_server = `\\paziresh-pc\d\cms_client`
	case 20:
		clinicx_name = `درمانگاه شبانه روزي فاطمه الزهراء س`
		clinic_name = `درمانگاه شبانه روزي فاطمه الزهراء س`
		clinic_addr = `آدرس مشهد قاسم آباد چهارراه مخابرات`
		clinic_lname = `آزمايشگاه تشخيص طبي و پاتولوژي درمانگاه فاطمه الزهراء س`
		server_name = `server-pc`
		database_name = `tpcms1`
		cms_client_server = `\\server-pc\e\cms_client`
		sql_user = `sa`
		sql_pass = `AAAaaa.`
	case 21:
		clinicx_name = `درمانگاه بسيجيان مهر شفاء تکاب`
		clinic_name = `درمانگاه بسيجيان مهر شفاء تکاب`
		server_name = `takab-pc`
		database_name = `tpcms1`
		sql_user = `sa`
		sql_pass = `AAAaaa.`
		cms_client_server = `\\takab-pc\e\cms_client`
	case 22:
		clinicx_name = `درمانگاه شبانه روزي طب پرداز`
		clinic_name = `درمانگاه شبانه روزي طب پرداز`
		clinic_addr = `آدرس بلوار پيروزي ميدان حر`
		clinic_lname = `آزمايشگاه تشخيص طبي درمانگاه پيروزي`
		clinic_lname = `آزمايشگاه پاتوبيولوژي و تشخيص پزشکي درمانگاه شبانه روزي پيروزي`
		server_name = `DESKTOP-3LH8BF7`
		database_name = `valiasrcms`
		sql_user = `sa`
		sql_pass = `AAAaaa.`
		cms_client_server = `\\DESKTOP-3LH8BF7\e\cms_client`
		cms_backup = `DESKTOP-3LH8BF7\e\backup`
	case 23:
		clinicx_name = `درمانگاه شبانه روزي امام حسين (ع)`
		clinic_name = `درمانگاه امام حسين (ع)`
		clinic_addr = `آدرس نيشابور`
		server_name = `192.168.1.100`
		database_name = `tpcms1`
		cms_client_server = `\\192.168.1.100\e\cms_client`
		sql_user = `sa`
		sql_pass = `AAAaaa.`
	case 24:
		clinicx_name = `درمانگاه شبانه روزي حكمت`
		clinic_name = `درمانگاه شبانه روزي حكمت`
		clinic_addr = `آدرس بجنورد طالقاني شرقي جنب شركت گاز`
		clinic_lname = `آزمايشگاه تشخيص طبي درمانگاه طالقاني`
		server_name = `modireyat`
		database_name = `tpcms1`
		sql_user = `sa`
		sql_pass = `AAAaaa.`
		cms_client_server = `\\modireyat\d\cms_client`
	case 25:
		clinicx_name = `درمانگاه شبانه روزي پيروزي`
		clinic_name = `درمانگاه شبانه روزي پيروزي`
		clinic_addr = `آدرس بلوار پيروزي ميدان حر`
		clinic_lname = `آزمايشگاه پاتوبيولوژي و تشخيص پزشکي پيروزي`
		server_name = `server-pc\tebpardaz`
		database_name = `tpcmsx2`
		sql_user = `sa`
		sql_pass = `AAAaaa.`
		cms_client_server = `\\server-pc\e\cms_client`
	case 26:
		clinicx_name = `درمانگاه سيدالشهداء گناباد`
		clinic_name = `درمانگاه سيدالشهداء گناباد`
		clinic_addr = `آدرس گناباد`
		server_name = `10.11.36.1`
		database_name = `tpcms1`
		cms_client_server = `\\10.11.36.1\e\cms_client`
		sql_user = `sa`
		sql_pass = `AAAaaa.`
	case 27:
		clinic_name = `درمانگاه شبانه روزي ولي عصر `
		clinicx_name = `درمانگاه شبانه روزي ولي عصر `
		server_name = `server-pc`
		database_name = `tpcms1`
		sql_user = `sa`
		sql_pass = `AAAaaa.`
		cms_client_server = `\\server-pc\e\cms_client`
	case 28:
		clinicx_name = `درمانگاه سماء`
		clinic_name = `درمانگاه سماء`
		clinic_addr = `آدرس : مشهد شهرک شهيد رجايي`
		clinic_lname = `آزمايشگاه تشخيص طبي سماء`
		server_name = `server-pc`
		database_name = `tpcmsx1`
		cms_client_server = `\\server-pc\f\cms_client`
	case 29:
		clinicx_name = `درمانگاه کوثر شاهرود`
		clinic_name = `درمانگاه کوثر شاهرود`
		clinic_addr = `آدرس : شاهرود - شهيد مطهري - جنب لشکر 58`
		clinic_lname = `آزمايشگاه تشخيص طبي درمانگاه کوثر شاهرود`
		server_name = `192.168.1.15`
		database_name = `tpcmsx3`
		sql_user = `sa`
		sql_pass = `AAAaaa.`
		cms_client_server = `\\192.168.1.15\f\cms_client`
	case 30:
		clinicx_name = `درمانگاه شبانه روزي گوهر سلامت`
		clinic_name = `درمانگاه شبانه روزي گوهر سلامت`
		clinic_addr = `آدرس مشهد خيابان هدايت`
		clinic_lname = `آزمايشگاه تشخيص طبي درمانگاه گوهر سلامت`
		server_name = `paziresh-pc\tebpardaz`
		database_name = `tpcmsx2`
		cms_client_server = `\\paziresh-pc\d\cms_client`
		sql_user = `sa`
		sql_pass = `AAAaaa.`
	case 31:
		clinicx_name = `درمانگاه شبانه روزي آزادگان`
		clinic_name = `درمانگاه شبانه روزي آزادگان`
		clinic_addr = `آدرس مشهد شهرک شهيد رجايي`
		clinic_lname = `آزمايشگاه تشخيص طبي درمانگاه آزادگان`
		server_name = `paziresh-pc\tebpardaz`
		database_name = `tpcmsx2`
		sql_user = `sa`
		sql_pass = `AAAaaa.`
		cms_client_server = `\\paziresh-pc\d\cms_client`
	case 32:
		clinicx_name = `درمانگاه شبانه روزي فارابي`
		clinic_name = `درمانگاه شبانه روزي فارابي`
		clinic_addr = `آدرس بجنورد - دو چنار`
		clinic_lname = `آزمايشگاه تشخيص طبي درمانگاه فارابي`
		server_name = `paziresh-pc`
		database_name = `tpcmsx2`
		sql_user = `sa`
		sql_pass = `AAAaaa.`
		cms_client_server = `\\paziresh-pc\f\cms_client`
	case 33:
		clinicx_name = `درمانگاه شبانه روزي سامت گستر توس`
		clinic_name = `درمانگاه شبانه روزي سلامت گستر توس`
		clinic_addr = `آدرس جناران`
		clinic_lname = `آزمايشگاه تشخيص طبي درمانگاه سلامت گستر توس`
		server_name = `paziresh-pc`
		database_name = `tpcmsx2`
		sql_user = `sa`
		sql_pass = `AAAaaa.`
		cms_client_server = `\\paziresh-pc\f\cms_client`
	case 34:
		clinicx_name = `درمانگاه شبانه روزي ساسان`
		clinic_name = `درمانگاه شبانه روزي ساسان`
		clinic_addr = `آدرس قوچان`
		clinic_lname = `آزمايشگاه تشخيص طبي درمانگاه ساسان`
		server_name = `paziresh-pc\tebpardaz`
		database_name = `tpcmsx2`
		sql_user = `sa`
		sql_pass = `AAAaaa.`
		cms_client_server = `\\paziresh-pc\f\cms_client`
	case 35:
		clinicx_name = `درمانگاه شبانه روزي حسين بن علي(ع)`
		clinic_name = `درمانگاه شبانه روزي حسين بن علي(ع)`
		clinic_addr = `آدرس مشهد ميدان بسيج`
		clinic_lname = `آزمايشگاه تشخيص طبي حسين بن علي(ع)`
		server_name = `192.168.1.104`
		sql_user = `sa`
		sql_pass = `AAAaaa.`
		database_name = `tpcmsx2`
		cms_client_server = `\\192.168.1.104\d\cms_client`
		cms_backup = `\\192.168.1.104\d\backup`
	case 36:
		clinicx_name = `درمانگاه شبانه روزي آزادشهر`
		clinic_name = `درمانگاه شبانه روزي آزادشهر`
		clinic_addr = `آدرس مشهد خيابان امامت`
		clinic_lname = `آزمايشگاه تشخيص طبي آزادشهر`
		server_name = `paziresh-pc`
		sql_user = `sa`
		sql_pass = `AAAaaa.`
		database_name = `tpcmsx1`
		cms_client_server = `\\paziresh-pc\c\cms_client`
	case 37:
		clinicx_name = `درمانگاه شبانه روزي شهيد شوريده`
		clinic_name = `درمانگاه شبانه روزي شهيد شوريده`
		clinic_addr = `آدرس مشهد ميدان جانباز`
		clinic_lname = `آزمايشگاه تشخيص طبي درمانگاه شهيد شوريده`

		server_name = `192.168.5.5`
		sql_user = `sa`
		sql_pass = `ShoridehCms14@4`
		database_name = `tpcmsx1`
		cms_client_server = `\\192.168.5.2\cms_client`
		cms_backup = `\\192.168.5.2\backup`
	case 38:
		clinicx_name = `درمانگاه شبانه روزي نسيم سلامت`
		clinic_name = `درمانگاه شبانه روزي نسيم سلامت`
		clinic_addr = `آدرس مشهد بلوار ميثاق`
		clinic_lname = `آزمايشگاه تشخيص طبي درمانگاه نسيم سلامت`
		server_name = `salamat`
		sql_user = `sa`
		sql_pass = `AAAaaa.`
		database_name = `abdol_cms95`
		cms_client_server = `\\salamat\d\cms_client`
	case 39:
		clinicx_name = `درمانگاه شبانه روزي محافظان سلامت طوس`
		clinic_name = `درمانگاه شبانه روزي  محافظان سلامت طوس`
		clinic_addr = `آدرس مشهد بلوار اماميه`
		clinic_lname = `آزمايشگاه تشخيص طبي  محافظان سلامت طوس`
		server_name = `server-pc`
		sql_user = `sa`
		sql_pass = `AAAaaa.`
		database_name = `valiasrcmsa`
		cms_client_server = `\\server-pc\d\cms_client`
	case 40:
		clinicx_name = `درمانگاه شبانه روزي علي اصغر`
		clinic_name = `درمانگاه شبانه روزي علي اصغر`
		clinic_addr = `آدرس شانديز خيابان ولي عصر بين 6 و 8`
		clinic_lname = `آزمايشگاه تشخيص طبي درمانگاه علي اصغر`
		server_name = `server-pc`
		sql_user = `sa`
		sql_pass = `AAAaaa.`
		database_name = `tpcmsx2`
		cms_client_server = `\\server-pc\f\cms_client`
	case 41:
		clinicx_name = `درمانگاه شبانه روزي امام جعفر صادق(ع)`
		clinic_name = `درمانگاه شبانه روزي امام جعفر صادق(ع)`
		clinic_addr = `آدرس تربت جام`
		clinic_lname = `آزمايشگاه تشخيص طبي درمانگاه امام جعفر صادق(ع)`
		server_name = `10.11.30.1`
		database_name = `tbcms`
		sql_user = `sa`
		sql_pass = `AAAaaa.`
		cms_client_server = `\\10.11.30.1\e\cms_client`
	case 42:
		clinicx_name = `درمانگاه شبانه روزي ايثارگران کاشمر`
		clinic_name = `درمانگاه شبانه روزي ايثارگران کاشمر`
		clinic_addr = `آدرس کاشمر`
		clinic_lname = `آزمايشگاه تشخيص طبي درمانگاه ايثارگران کاشمر`
		server_name = `10.11.31.1`
		database_name = `kashmarcms`
		sql_user = `sa`
		sql_pass = `AAAaaa.`
		cms_client_server = `\\10.11.31.1\e\cms_client`
	case 43:
		clinicx_name = `درمانگاه ايثارگران امام حسين (ع)`
		clinic_name = `درمانگاه ايثارگران امام حسين (ع)`
		clinic_addr = `آدرس سبزوار`
		clinic_lname = `آزمايشگاه تشخيص طبي ايثارگران امام حسين (ع)`
		server_name = `10.11.32.1`
		database_name = `sabzevarcms`
		sql_user = `sa`
		sql_pass = `AAAaaa.`
		cms_client_server = `\\10.11.32.1\e\cms_client`
	case 44:
		clinicx_name = `درمانگاه شبانه روزي آريان ثامن`
		clinic_name = `درمانگاه شبانه روزي آريان ثامن`
		clinic_addr = `آدرس مشهد بلوار توس بين توس 100و102`
		clinic_lname = `آزمايشگاه تشخيص طبي درمانگاه آريان ثامن`
		server_name = `paziresh-pc`
		database_name = `tpcmsx2`
		sql_user = `sa`
		sql_pass = `AAAaaa.`
		cms_client_server = `\\paziresh-pc\e\cms_client`
	case 45:
		clinicx_name = `درمانگاه بعثت گرگان`
		clinic_name = `درمانگاه بعثت گرگان`
		server_name = `172.18.217.34`
		database_name = `tpcms1`
		sql_user = `sa`
		sql_pass = `AAAaaa.`
		cms_client_server = `\\172.18.217.34\e\cms_client`
	case 46:
		clinicx_name = `درمانگاه امام هادي (ع)`
		clinic_name = `درمانگاه امام هادي (ع)`
		server_name = `server`
		database_name = `tpcms98`
		sql_user = `sa`
		sql_pass = `AAAaaa.`
		cms_client_server = `\\server\e\cms_client`
	case 47:
		clinicx_name = `درمانگاه ولايت`
		clinic_name = `درمانگاه ولايت`
		server_name = `srv-tp`
		database_name = `abdol_cms95`
		sql_user = `sa`
		sql_pass = `AAAaaa.`
		cms_client_server = `\\srv-tp\d\cms_client`
	case 48:
		clinicx_name = `دندانپزشکي حضرت رسول اکرم (ص) بيرجند`
		clinic_name = `دندانپزشکي حضرت رسول اکرم (ص) بيرجند`
		server_name = `birjand`
		database_name = `abdol_cms95`
		sql_user = `sa`
		sql_pass = `AAAaaa.`
		cms_client_server = `\\birjand\e\cms_client`
	case 49:
		clinicx_name = `درمانگاه شهيد خسروزاده`
		clinic_name = `درمانگاه شهيد خسروزاده`
		clinic_addr = `آدرس آذربايجان غربي شاهين دژ بلوار پاسداران جنب سپاه ناحيه`
		clinic_lname = `آزمايشگاه تشخيص طبي شهيد خسروزاده`
		server_name = `DESKTOP-5K63PI6`
		database_name = `tpcms1`
		sql_user = `sa`
		sql_pass = `AAAaaa.`
		cms_client_server = `\\DESKTOP-5K63PI6\d\cms_client`
	case 50:
		clinicx_name = `درمانگاه ايثار`
		clinic_name = `درمانگاه ايثار`
		clinic_addr = `آدرس زاهدان`
		clinic_lname = `آزمايشگاه تشخيص طبي ايثار`
		server_name = `server-pc`
		database_name = `tpcms1`
		sql_user = `sa`
		sql_pass = `AAAaaa.`
		cms_client_server = `\\server-pc\d\cms_client`
	case 51:
		clinicx_name = `درمانگاه گلستان`
		clinic_name = `درمانگاه گلستان`
		clinic_addr = `آدرس شيراز`
		clinic_lname = `آزمايشگاه تخصصي تشخيص طبي گلستان`
		server_name = `172.18.169.90`
		database_name = `tpcms1402`
		sql_user = `sa`
		sql_pass = `AAAaaa.`
		cms_client_server = `\\172.18.169.90\e\cms_client`
	case 52:
		clinicx_name = `درمانگاه ولايت`
		clinic_name = `درمانگاه ولايت`
		clinic_addr = `آدرس آمل`
		clinic_lname = `آزمايشگاه تشخيص طبي ولايت`
		server_name = `172.18.216.194`
		database_name = `tpcms1`
		sql_user = `sa`
		sql_pass = `AAAaaa.`
		cms_client_server = `\\172.18.216.194\e\cms_client`
	case 53:
		clinicx_name = `درمانگاه شفا`
		clinic_name = `درمانگاه شفا`
		clinic_addr = `آدرس ياسوج نجف آباد مسکن مهر`
		clinic_lname = `آزمايشگاه تشخيص طبي شفا`
		server_name = `s_yasoj`
		database_name = `tpcms1`
		// sql_user = `
		// sql_pass=`
		cms_client_server = `\\s_yasoj\d\cms_client`
	case 54:
		clinicx_name = `درمانگاه شبانه روزي ايرانيان`
		clinic_name = `درمانگاه شبانه روزي ايرانيان`
		clinic_addr = `آدرس بلوار دوم طبرسي نبش طبرسي 50`
		clinic_lname = `آزمايشگاه تشخيص طبي ايرانيان`
		server_name = `paziresh-pc`
		database_name = `tpcmsx1`
		sql_user = `sa`
		sql_pass = `AAAaaa.`
		cms_client_server = `\\paziresh-pc\f\cms_client`
	case 55:
		clinicx_name = `درمانگاه شبانه روزي حکيمان`
		clinic_name = `درمانگاه شبانه روزي حکيمان`
		clinic_addr = `آدرس شهرک سيدي بلوار صبا صبا 30`
		clinic_lname = `آزمايشگاه تشخيص طبي حکيمان`
		server_name = `user2-pc`
		database_name = `valiasrcms`
		sql_user = `sa`
		sql_pass = `AAAaaa.`
		cms_client_server = `\\user2-pc\d\cms_client`
	case 56:
		clinicx_name = `درمانگاه شبانه روزي عدالت`
		clinic_name = `درمانگاه شبانه روزي عدالت`
		clinic_addr = `آدرس مشهد جاده سيمان بين رسالت 116 و 118`
		clinic_lname = `آزمايشگاه تشخيص طبي عدالت`
		server_name = `paziresh-pc`
		database_name = `tpcmsx1`

		sql_user = `sa`
		sql_pass = `AAAaaa.`
		cms_client_server = `\\paziresh-pc\e\cms_client`

	case 57:
		clinicx_name = `درمانگاه نبوت`
		clinic_name = `درمانگاه نبوت`
		clinic_addr = `آدرس بردسکن`
		clinic_lname = `آزمايشگاه تشخيص طبي نبوت`

		server_name = `server-pc`
		database_name = `tpcms1`

		sql_user = `sa`
		sql_pass = `AAAaaa.`
		cms_client_server = `\\server-pc\f\cms_client`

	case 58:
		clinicx_name = `درمانگاه ايثار 3`
		clinic_name = `درمانگاه ايثار 3`
		server_name = `192.168.1.2`
		database_name = `eisar2`

		sql_user = `sa`
		sql_pass = `AAAaaa.`
		cms_client_server = `\\192.168.1.2\d\cms_client`

	case 59:
		clinicx_name = `درمانگاه شهداي بندرترکمن`
		clinic_name = `درمانگاه شهداي بندرترکمن`
		server_name = `172.18.218.98`
		database_name = `tpcms1`

		sql_user = `sa`
		sql_pass = `AAAaaa.`
		cms_client_server = `\\172.18.218.98\f\cms_client`

	case 60:
		clinicx_name = `درمانگاه شبانه روزي قائم مقام`
		clinic_name = `درمانگاه قائم مقام`
		server_name = `paziresh-pc`
		database_name = `tpcms1`

		sql_user = `sa`
		sql_pass = `AAAaaa.`
		cms_client_server = `\\paziresh-pc\c\cms_client`

	case 61:
		clinicx_name = `درمانگاه شبانه روزي وحدت`
		clinic_name = `درمانگاه شبانه روزي وحدت`
		clinic_addr = `آدرس فريمان امام خميني 4`
		clinic_lname = `آزمايشگاه تشخيص طبي درمانگاه وحدت`

		server_name = `paziresh-pc\tebpardaz`
		database_name = `tpcmsx2`
		sql_user = `sa`
		sql_pass = `AAAaaa.`

		cms_client_server = `\\paziresh-pc\e\cms_client`
	case 62:
		clinicx_name = `درمانگاه شبانه روزي زرمهر`
		clinic_name = `درمانگاه شبانه روزي زرمهر`
		clinic_addr = `آدرس خواجه ربيع روبروي آرامگاه`
		clinic_lname = `آزمايشگاه تشخيص طبي درمانگاه زرمهر`

		server_name = `paziresh-pc`
		database_name = `tpcmsx2`
		sql_user = `sa`
		sql_pass = `AAAaaa.`

		cms_client_server = `\\paziresh-pc\e\cms_client`
	case 63:
		clinicx_name = `درمانگاه شبانه روزي شفا`
		clinic_name = `درمانگاه شفا`
		clinic_addr = `آدرس داراب بلوار امام خميني جنب پاساژ سينا`
		clinic_lname = `آزمايشگاه تشخيص طبي شفا`

		server_name = `172.18.216.98`
		database_name = `tpcms97`

		sql_user = `sa`
		sql_pass = `AAAaaa.`
		cms_client_server = `\\172.18.216.98\c\cms_client`

	case 64:
		clinicx_name = `درمانگاه شبانه روزي زائر`
		clinic_name = `درمانگاه شبانه روزي زائر`
		clinic_addr = `آدرس مشهد خيابان گاز يکم جنب داروخانه`
		clinic_lname = `آزمايشگاه تشخيص طبي زائر`

		server_name = `paziresh-pc`
		database_name = `tpcmsx2`
		sql_user = `sa`
		sql_pass = `AAAaaa.`
		cms_client_server = `\\paziresh-pc\f\cms_client`

	case 65:
		clinicx_name = `درمانگاه شبانه روزي انديشه سلامت`
		clinic_name = `درمانگاه شبانه روزي انديشه سلامت`
		clinic_addr = `آدرس :مشهد-ميدان معراج-توس 41-بين شهيد درودي 9 و 11`
		clinic_lname = `آزمايشگاه تشخيص طبي انديشه سلامت`

		server_name = `paziresh-pc`
		database_name = `tpcmsx2`
		sql_user = `sa`
		sql_pass = `AAAaaa.`
		cms_client_server = `\\paziresh-pc\f\cms_client`

	case 66:
		clinicx_name = `درمانگاه شبانه روزي سلامت فکوري`
		clinic_name = `درمانگاه شبانه روزي سلامت فکوري`
		clinic_addr = `آدرس : مشهد بلوار شهيد فکوري`
		clinic_lname = `آزمايشگاه تشخيص طبي شهيد فکوري`

		server_name = `paziresh-pc2`
		database_name = `tpcmsx2`
		sql_user = `sa`
		sql_pass = `AAAaaa.`
		cms_client_server = `\\paziresh-pc2\e\cms_client`

	case 67:

		clinicx_name = ` نسخه تستي `
		clinic_name = ` نسخه تستي `

		server_name = `masoud-pc`
		database_name = `tpcms1402`

		sql_user = `sa`
		sql_pass = `AAAaaa.`
		cms_client_server = `\\masoud-pc\d\cms_client`

	case 68:
		clinicx_name = ` کلينيک دندانپزشکي مهر شفا `
		clinic_name = ` کلينيک دندانپزشکي مهر شفا `
		clinic_addr = `آدرس `

		server_name = `zx-pc`
		database_name = `tpcms97`

		sql_user = `sa`
		sql_pass = `AAAaaa.`
		cms_client_server = `\\zx-pc\d\cms_client`

	case 69:
		clinicx_name = `درمانگاه شبانه روزي سلامت توس` // رامتين قديم
		clinic_name = `درمانگاه شبانه روزي سلامت توس `
		clinic_addr = `آدرس : مشهد نبش امام هادي 2`
		clinic_lname = `آزمايشگاه تشخيص طبي درمانگاه سلامت توس`

		server_name = `paziresh-pc`
		database_name = `tpcmsx2`
		sql_user = `sa`
		sql_pass = `AAAaaa.`
		cms_client_server = `\\paziresh-pc\f\cms_client`

	case 70:
		clinicx_name = `موسسه تامين درمان خراسان رضوي`
		clinic_name = `موسسه تامين درمان خراسان رضوي`
		clinic_addr = `آدرس چهارراه عبدالمطلب`
		clinic_lname = `آزمايشگاه تشخيص طبي موسسه تامين درمان خراسان رضوي`
		server_name = `hesab-pc`
		database_name = `tpcms97`

		sql_user = `sa`
		sql_pass = `AAAaaa.`
		cms_client_server = `\\hesab-pc\d\cms_client`

	case 71:
		clinicx_name = ` کلينيک دندانپزشکي سلام `
		clinic_name = ` کلينيک دندانپزشکي سلام `
		clinic_addr = `آدرس گرگان خ ولي عصر-عدالت 7-مقابل مرکز جراحي کاپري `
		server_name = `classic-pc`
		database_name = `tpcms97`
		sql_user = `sa`
		sql_pass = `AAAaaa.`
		cms_client_server = `\\classic-pc\e\cms_client`

	case 72:
		clinicx_name = `درمانگاه شبانه روزي پاسارگاد`
		clinic_name = `درمانگاه شبانه روزي پاسارگاد`
		clinic_addr = `آدرس مشهد کوي اميرالمومنين`
		clinic_lname = `آزمايشگاه تشخيص طبي درمانگاه پاسارگاد`
		server_name = `paziresh-pc`
		database_name = `tpcmsx2`
		sql_user = `sa`
		sql_pass = `AAAaaa.`
		cms_client_server = `\\paziresh-pc\f\cms_client`
	case 73:
		clinicx_name = `درمانگاه شبانه روزي الغدير`
		clinic_name = `درمانگاه شبانه روزي الغدير`
		clinic_addr = `آدرس مشهدنبش سناباد 53`
		clinic_lname = `آزمايشگاه تشخيص طبي الغدير`
		server_name = `paziresh-pc`
		database_name = `tpcmsx2`
		sql_user = `sa`
		sql_pass = `AAAaaa.`
		cms_client_server = `\\paziresh-pc\f\cms_client`
	case 74:
		clinicx_name = `درمانگاه امام علي (ايثار 4)`
		clinic_name = `درمانگاه امام علي (ايثار 4)`
		clinic_addr = `آدرس اهواز ملاشيعه خ کمربندي پشت کلانتري 28`
		clinic_lname = `آزمايشگاه تخصصي تشخيص طبي امام علي`
		server_name = `server-pc`
		database_name = `tpcms1`

		sql_user = `sa`
		sql_pass = `AAAaaa.`
		cms_client_server = `\\server-pc\c\cms_client`

	case 75:
		clinicx_name = `درمانگاه ولايت`
		clinic_name = `درمانگاه ولايت`
		clinic_addr = `آدرس تبريز`
		clinic_lname = `آزمايشگاه تخصصي تشخيص طبي ولايت`
		server_name = `win-ildge4ah2ad`
		database_name = `tpcms98`

		sql_user = `sa`
		sql_pass = `AAAaaa.`
		cms_client_server = `\\win-ildge4ah2ad\e\cms_client`

	case 76:
		clinicx_name = `درمانگاه شبانه روزي دکتر دهقاني`
		clinic_name = `درمانگاه شبانه روزي دکتر دهقاني`
		clinic_addr = `آدرس مشهدشهرک شهيد رجايي مهريز2`
		clinic_lname = `آزمايشگاه تشخيص طبي دکتر دهقاني`
		server_name = `paziresh-pc`
		database_name = `tpcmsx2`
		sql_user = `sa`
		sql_pass = `AAAaaa.`
		cms_client_server = `\\paziresh-pc\f\cms_client`
	case 77:
		clinicx_name = `درمانگاه شبانه روزي شفاء`
		clinic_name = `درمانگاه شبانه روزي شفاء`
		clinic_addr = `آدرس تربت جام`
		clinic_lname = `آزمايشگاه تشخيص طبي شفاء`
		server_name = `paziresh-pc`
		database_name = `tpcmsx2`
		sql_user = `sa`
		sql_pass = `AAAaaa.`
		cms_client_server = `\\paziresh-pc\f\cms_client`
	case 78:
		clinicx_name = `درمانگاه شبانه روزي حکيم توس`
		clinic_name = `درمانگاه شبانه روزي حکيم توس`
		clinic_addr = `آدرس مشهد نبش پيروزي 67`
		clinic_lname = `آزمايشگاه تشخيص طبي حکيم توس`
		server_name = `server-pc\tebpardaz`
		database_name = `tpcmsx2`
		sql_user = `sa`
		sql_pass = `AAAaaa.`
		cms_client_server = `\\server-pc\f\cms_client`
	case 79:
		clinicx_name = `کلينيک دندانپزشکي دکتر پورنظري`
		clinic_name = `کلينيک دندانپزشکي دکتر پورنظري`
		clinic_addr = `آدرس مشهد`
		clinic_lname = `کلينيک دندانپزشکي دکتر پورنظري`
		server_name = `paziresh-pc\tebpardaz`
		database_name = `tpcmsx2`
		sql_user = `sa`
		sql_pass = `AAAaaa.`
		cms_client_server = `\\paziresh-pc\d\cms_client`
	case 80:
		clinicx_name = `درمانگاه شبانه روزي عبدالمطلب`
		clinic_name = `درمانگاه عبدالمطلب`
		clinic_addr = `آدرس چهارراه عبدالمطلب`
		clinic_lname = `آزمايشگاه تشخيص طبي عبدالمطلب`
		server_name = `windows-vph1d12b`
		database_name = `abdol_cms`

		sql_user = `sa`
		sql_pass = `AAAaaa.`
		cms_client_server = `\\windows-vph1d12b\e\cms_client`

	case 81:
		clinicx_name = `درمانگاه شبانه روزي بقيه ا...`
		clinic_name = `درمانگاه بقيه ا...`
		clinic_lname = `آزمايشگاه تشخيص طبي بقيه ا...`
		clinic_addr = `آدرس چهارراه فرامرز-نبش رسالت`

		server_name = `baghi-pc`
		database_name = `baghi_cms`
		cms_client_server = `\\baghi-pc\e\cms_client`

	case 82:
		clinicx_name = `درمانگاه شبانه روزي شهيد رجايي`
		clinic_name = `درمانگاه شهيد رجايي`
		clinic_addr = `آدرس خيابان نخريسي کوچه چمن`
		clinic_lname = `آزمايشگاه تشخيص طبي شهيدرجايي`

		server_name = `rajaei-pc`
		database_name = `rajaei`

		sql_user = `sa`
		sql_pass = `AAAaaa.`
		cms_client_server = `\\rajaei-pc\f\cms_client`

	case 83:
		clinicx_name = `کلينيک دندانپزشکي صدف`
		clinic_name = `کلينيک دندانپزشکي صدف`
		clinic_addr = `آدرس مشهد چهارراه مخابرات`
		clinic_lname = `کلينيک دندانپزشکي صدف`

		server_name = `server-pc`
		database_name = `tpcmsx2`
		sql_user = `sa`
		sql_pass = `AAAaaa.`
		cms_client_server = `\\server-pc\cms_client`
	case 84:
		clinicx_name = `آزمايشگاه تشخيص پزشکي دکتر وداد`
		clinic_name = `آزمايشگاه تشخيص پزشکي دکتر وداد`
		clinic_addr = `آدرس مشهد `
		clinic_lname = `آزمايشگاه تشخيص پزشکي دکتر وداد`

		server_name = `server-pc`
		database_name = `tpcmsx2`

		sql_user = `sa`
		sql_pass = `AAAaaa.`
		cms_client_server = `\\server-pc\d\cms_client`

		cms_backup = `\\server-pc\d\backup`
	case 85:
		clinicx_name = `درمانگاه شبانه روزي شفا`
		clinic_name = `درمانگاه شفا`
		clinic_addr = `آدرس شيراز ني ريز`
		clinic_lname = `آزمايشگاه تشخيص طبي شفا`

		server_name = `172.18.169.35`
		database_name = `tpcms98`

		sql_user = `sa`
		sql_pass = `AAAaaa.`
		cms_client_server = `\\172.18.169.35\e\cms_client`

	case 86:
		clinicx_name = `مجتمع پزشکي سلامت`
		clinic_name = `مجتمع پزشکي سلامت`
		clinic_addr = `آدرس تايباد`
		clinic_lname = `آزمايشگاه تشخيص طبي مجتمع پزشکي سلامت`

		server_name = `paziresh-pc`
		database_name = `tpcms98`

		sql_user = `sa`
		sql_pass = `AAAaaa.`
		cms_client_server = `\\paziresh-pc\d\cms_client`

	case 87:
		clinicx_name = `درمانگاه امام هادي (ع)`
		clinic_name = `درمانگاه امام هادي (ع)`
		clinic_addr = `آدرس مشهد سيدي`
		clinic_lname = `آزمايشگاه تشخيص طبي درمانگاه امام هادي(ع)`

		server_name = `192.168.1.3`
		database_name = `tpcmsx2`

		sql_user = `sa`
		sql_pass = `AAAaaa.`
		cms_client_server = `\\192.168.1.3\d\cms_client`

	case 88:
		clinicx_name = `آزمايشگاه درمانگاه رايحه ارديبهشت`
		clinic_name = `آزمايشگاه درمانگاه رايحه ارديبهشت`
		clinic_addr = `آدرس مشهد سيدرضي`
		clinic_lname = `آزمايشگاه تشخيص طبي درمانگاه رايحه ارديبهشت`
		server_name = `forosh`
		sql_user = `sa`
		sql_pass = `AAAaaa.`
		database_name = `valiasrcms`
		cms_client_server = `\\forosh\e\cms_client`
		cms_backup = `\\forosh\e\backup`
	case 89:
		clinicx_name = `درمانگاه شبانه روزي ولي عصر`
		clinic_name = `درمانگاه شبانه روزي ولي عصر`
		clinic_addr = `آدرس نيشابور ضلع غربي تقاطع بلوار فضل و بلوار ولي عصر`
		clinic_lname = `آزمايشگاه تشخيص طبي درمانگاه ولي عصر`
		server_name = `server-pc`
		database_name = `tpcmsx2`
		sql_user = `sa`
		sql_pass = `AAAaaa.`
		cms_client_server = `\\server-pc\d\cms_client`

	case 90:
		clinicx_name = `مطب آقاي دکتر سميعي`
		clinic_name = `مطب آقاي دکتر سميعي`
		clinic_addr = `آدرس شهرک شهيد رجايي - حر 1 - مهريز 2`
		clinic_lname = `آزمايشگاه تشخيص طبي`
		server_name = `paziresh-pc`
		database_name = `tpcmsx2`
		sql_user = `sa`
		sql_pass = `AAAaaa.`
		cms_client_server = `\\paziresh-pc\f\cms_client`

	case 91:
		clinicx_name = `درمانگاه سامان سلامت`
		clinic_name = `درمانگاه سامان سلامت`
		clinic_addr = `آدرس مشهد دانش آموز 2`
		clinic_lname = `آزمايشگاه تشخيص طبي`
		server_name = `endoserver`
		database_name = `tpcmsx2`
		sql_user = `sa`
		sql_pass = `AAAaaa.`
		cms_client_server = `\\endoserver\d\cms_client`
		cms_backup = `\\endoserver\d\backup`
	case 92:
		clinicx_name = `درمانگاه تخصصي ديابت مشهد`
		clinic_name = `درمانگاه تخصصي ديابت مشهد`
		clinic_addr = `آدرس مشهد بلوار وکيل آباد`
		clinic_lname = `آزمايشگاه تشخيص طبي درمانگاه تخصصي ديابت مشهد`

		server_name = `server-az`
		database_name = `tpcmsx2`

		sql_user = `sa`
		sql_pass = `AAAaaa.`
		cms_client_server = `\\server-az\d\cms_client`

	case 93:
		clinicx_name = `درمانگاه تخصصي داخلي هدايت`
		clinic_name = `درمانگاه تخصصي داخلي هدايت`
		clinic_addr = `آدرس : مشهد بلوار هدايت`
		clinic_lname = `آزمايشگاه تشخيص طبي درمانگاه هدايت`

		server_name = `paziresh-pc`
		database_name = `tpcmsx1`
		sql_user = `sa`
		sql_pass = `AAAaaa.`
		cms_client_server = `\\paziresh-pc\e\cms_client`
	case 94:
		clinicx_name = `درمانگاه خاتم الانبياء کلاله`
		clinic_name = `درمانگاه خاتم الانبياء کلاله`
		clinic_addr = `کلاله`
		clinic_lname = `آزمايشگاه تشخيص طبي درمانگاه خاتم الانبياء کلاله`
		server_name = `sr_ckhatam`
		database_name = `tpcms98`

		sql_user = `sa`
		sql_pass = `AAAaaa.`
		cms_client_server = `\\sr_ckhatam\d\cms_client`

	case 95:
		clinicx_name = `درمانگاه امام محمد باقر (ع)`
		clinic_name = `درمانگاه امام محمد باقر(ع)`
		clinic_addr = `آدرس مشهد ميدان ابوطالب نبش ابوطالب 20 تلفن 0513711544`
		clinic_lname = `آزمايشگاه تشخيص طبي امام محمدباقر(ع)`

		server_name = `172.16.1.3`
		database_name = `tpcms2`
		sql_user = `sa`
		sql_pass = `AAAaaa.`
		cms_client_server = `\\server\D\cms_client`

	case 96:
		clinicx_name = `درمانگاه شهداء بسيج گچساران`
		clinic_name = `درمانگاه شهداء بسيج گچساران`
		clinic_addr = `آدرس گچساران بلوار گلستان نبش گلستان 8`
		clinic_lname = `آزمايشگاه تشخيص طبي شهداء بسيج گچساران`

		server_name = `gachsaran`
		database_name = `tpcms99`
		sql_user = `sa`
		sql_pass = `AAAaaa.`
		cms_client_server = `\\gachsaran\d\cms_client`

	case 97:
		clinicx_name = `درمانگاه ثامن الائمه (ع)`
		clinic_name = `درمانگاه ثامن الائمه (ع)`
		clinic_addr = `آدرس 8`
		clinic_lname = `آزمايشگاه تشخيص طبي درمانگاه ثامن الائمه (ع)`

		server_name = `paziresh-pc`
		database_name = `tpcms2`
		sql_user = `sa`
		sql_pass = `AAAaaa.`
		cms_client_server = `\\paziresh-pc\d\cms_client`

	case 98:
		clinicx_name = `مطب دکتر سيف`
		clinic_name = `مطب دکتر سيف`
		clinic_addr = `آدرس احمد آباد بين عارف و پرستار`
		clinic_lname = `آزمايشگاه تشخيص طبي مطب دکتر سيف`

		server_name = `paziresh-pc`
		database_name = `tpcms3`
		sql_user = `sa`
		sql_pass = `AAAaaa.`
		cms_client_server = `\\paziresh-pc\e\cms_client`

	case 99:
		clinicx_name = `درمانگاه امام محمد باقر (ع)`
		clinic_name = `درمانگاه امام محمد باقر(ع)`
		clinic_addr = `آدرس مشهد ميدان ابوطالب`
		clinic_lname = `آزمايشگاه تشخيص طبي امام محمدباقر(ع)`

		server_name = `192.168.50.105`
		database_name = `tpcms2`
		sql_user = `sa`
		sql_pass = `AAAaaa.`
		cms_client_server = `\\192.168.50.105\f\cms_client`

	case 100:
		clinicx_name = `درمانگاه بيمارستان امام سجاد(ع)`
		clinic_name = `درمانگاه بيمارستان امام سجاد(ع)`
		clinic_addr = `آدرس مشهد ميدان ابوطالب`
		clinic_lname = `آزمايشگاه تشخيص طبي درمانگاه بيمارستان امام سجاد(ع)`

		server_name = `paziresh-pc`
		database_name = `tpcms3`
		sql_user = `sa`
		sql_pass = `AAAaaa.`
		cms_client_server = `\\paziresh-pc\d\cms_client`

	case 101:
		clinicx_name = `درمانگاه ايثار 5`
		clinic_name = `درمانگاه ايثار 5`
		clinic_addr = `آدرس اهواز -شهرستان کارون بلوار مدرس`
		clinic_lname = `آزمايشگاه تشخيص طبي ايثار 5`

		server_name = `192.168.1.2`
		database_name = `tpcms99`

		sql_user = `sa`
		sql_pass = `AAAaaa.`
		cms_client_server = `\\192.168.1.2\d\cms_client`

	case 102:
		clinicx_name = `درمانگاه شبانه روزي سلامت پارسيان`
		clinic_name = `درمانگاه شبانه روزي سلامت پارسيان`
		clinic_addr = `آدرس مشهد جاده سيمان همت آباد جنب رسالت 129`
		clinic_lname = `آزمايشگاه درمانگاه شبانه روزي سلامت پارسيان`

		server_name = `paziresh-pc\tebpardaz`
		database_name = `tpcmsx2`

		sql_user = `sa`
		sql_pass = `AAAaaa.`
		cms_client_server = `\\paziresh-pc\d\cms_client`

	case 103:
		clinicx_name = `کلينيک شبانه روزي شفاگر`
		clinic_name = `کلينيک شبانه روزي شفاگر`
		clinic_addr = `آدرس مشهد خواجه ربيع بلوار 22 بهمن `
		clinic_lname = `آزمايشگاه کلينيک شفاگر`

		server_name = `paziresh-pc\tebpardaz`
		database_name = `tpcms2`

		sql_user = `sa`
		sql_pass = `AAAaaa.`
		cms_client_server = `\\paziresh-pc\f\cms_client`

	case 104:
		clinicx_name = `کلينيک شبانه روزي حضرت رضا`
		clinic_name = `کلينيک شبانه روزي حضرت رضا`
		clinic_addr = `آدرس مشهد چهاراه ميدان بار `
		clinic_lname = `آزمايشگاه درمانگاه دکتر پورحاجيان`

		server_name = `paziresh-pc\tebpardaz`
		database_name = `tpcms`

		sql_user = `sa`
		sql_pass = `AAAaaa.`
		cms_client_server = `\\paziresh-pc\e\cms_client`

	case 105:
		clinicx_name = `ساختمان پزشکان شهيد رجايي`
		clinic_name = `ساختمان پزشکان شهيد رجايي`
		clinic_addr = `آدرس مشهد شهرک شهيد رجايي`
		clinic_lname = `آزمايشگاه ساختمان پزشکان شهيد رجايي`

		server_name = `paziresh-pc`
		database_name = `tpcms`

		sql_user = `sa`
		sql_pass = `AAAaaa.`
		cms_client_server = `\\paziresh-pc\d\cms_client`

	case 106:
		clinicx_name = `درمانگاه آفرينش نسل مانا`
		clinic_name = `درمانگاه آفرينش نسل مانا`
		clinic_addr = `آدرس مشهد کوهسنگي 1`
		clinic_lname = `آزمايشگاه درمانگاه آفرينش نسل مانا`

		server_name = `server\teb_pardaz`
		database_name = `tpcms`

		sql_user = `sa`
		sql_pass = `AAAaaa.`
		cms_client_server = `\\server\cms_client`

	case 107:
		clinicx_name = `درمانگاه شبانه روزي پيروزي حسابداري`
		clinic_name = `درمانگاه شبانه روزي پيروزي`
		clinic_addr = `آدرس بلوار پيروزي ميدان حر`
		clinic_lname = `آزمايشگاه تشخيص طبي درمانگاه پيروزي`

		server_name = `laptop-pc`
		database_name = `tpcmsx2`
		sql_user = `sa`
		sql_pass = `AAAaaa.`
		cms_client_server = `\\laptop-pc\e\cms_client`

	case 108:
		clinic_name = `پلي کلينيک نسل اميد`
		clinicx_name = `پلي کلينيک نسل اميد`
		clinic_addr = `آدرس پاستور 5`
		clinic_lname = `آزمايشگاه پلي کلينيک نسل اميد`

		server_name = `tpserver`
		database_name = `tpcms2`
		cms_client_server = `\\tpserver\d\cms_client`

		sql_user = `sa`
		sql_pass = `AAAaaa.`
	case 109:
		clinicx_name = `درمانگاه سلامت آوران`
		clinic_name = `درمانگاه سلامت آوران`
		clinic_addr = `آدرس مشهد بين مجيديه 12 و 14`
		clinic_lname = `آزمايشگاه تشخيص طبي درمانگاه سلامت آوران`

		server_name = `192.168.5.22\tebpardaz`
		sql_user = `sa`
		sql_pass = `AAAaaa.`
		database_name = `tpcmsx1`
		cms_client_server = `\\192.168.5.22\tebpardaz\cms_client`
		cms_backup = `\\192.168.5.22\tebpardaz\backup`

	case 110:
		clinicx_name = `مطب پزشکان`
		clinic_name = `مطب پزشکان`
		clinic_addr = `آدرس مشهد شهرک شهيد رجايي 13`
		clinic_lname = `آزمايشگاه مطب پزشکان `

		server_name = `paziresh-pc\tebpardaz`
		database_name = `tpcmsx1`

		sql_user = `sa`
		sql_pass = `AAAaaa.`
		cms_client_server = `\\paziresh-pc\d\cms_client`

	case 111:
		clinicx_name = `درمانگاه خيريه قائم`
		clinic_name = `درمانگاه خيريه قائم`
		clinic_addr = `آدرس مشهد ميدان 17 شهريور -17 شهريور 6 شمالي ابتداي خيابان شهيد صدوقي جنب بانک صادرات`
		clinic_lname = `آزمايشگاه تشخيص طبي قائم`

		server_name = `server1\tebpardaz`
		database_name = `tpcms2`
		sql_user = `sa`
		sql_pass = `AAAaaa.`
		cms_client_server = `\\server1\e\cms_client`

	case 112:
		clinic_name = `راديولوژي و سونوگرافي بينش نوين`
		clinicx_name = `راديولوژي و سونوگرافي بينش نوين`
		clinic_name = `راديولوژي و سونوگرافي بينش نوين`
		clinic_addr = `آدرس مشهد احمد آباد پرستار 1 ساختمان پزشکان نگين`
		clinic_lname = `راديولوژي و سونوگرافي بينش نوين`

		server_name = `paziresh-pc`
		database_name = `tprad`
		sql_user = `sa`
		sql_pass = `AAAaaa.`
		cms_client_server = `\\paziresh-pc\g\cms_client`

	case 113:
		clinic_name = `راديولوژي و سونوگرافي انديشه`
		clinicx_name = `راديولوژي و سونوگرافي انديشه`
		clinic_name = `راديولوژي و سونوگرافي انديشه`
		clinic_addr = `آدرس طلاب - مفتح 14 - ساختمان پزشکان انديشه`
		clinic_lname = `راديولوژي و سونوگرافي انديشه`

		server_name = `paziresh-pc`
		database_name = `tprad`
		sql_user = `sa`
		sql_pass = `AAAaaa.`
		cms_client_server = `\\paziresh-pc\f\cms_client`

	case 114:
		clinicx_name = `درمانگاه شبانه روزي مقداد`
		clinic_name = `درمانگاه شبانه روزي مقداد`
		clinic_addr = `آدرس مشهد - مطهري شمالي 54 تلفن 37323232`
		clinic_lname = `آزمايشگاه تشخيص طبي درمانگاه مقداد`

		server_name = `192.168.1.14`
		database_name = `cmsdatabase`
		sql_user = `sa`
		sql_pass = `AAAaaa.`
		cms_client_server = `\\192.168.1.14\c\cms_client`
		cms_backup = `\\192.168.1.14\c\backup`

	case 115:
		clinic_name = `راديولوژي و سونوگرافي پارسه (دکتر علم الهدايي)`
		clinicx_name = `راديولوژي و سونوگرافي پارسه (دکتر علم الهدايي)`
		clinic_name = `راديولوژي و سونوگرافي پارسه (دکتر علم الهدايي)`
		clinic_addr = `آدرس مشهد - چهارراه دکترا کوچه درمان`
		clinic_lname = `راديولوژي و سونوگرافي پارسه (دکتر علم الهدايي)`

		server_name = `paziresh-pc\tebpardaz`
		sql_user = `sa`
		sql_pass = `AAAaaa.`
		database_name = `tprad`
		cms_client_server = `\\paziresh-pc\e\cms_client`
		cms_backup = `\\paziresh-pc\e\backup`

	case 116:
		clinicx_name = `درمانگاه شبانه روزي محب مهر`
		clinic_name = `درمانگاه شبانه روزي محب مهر`
		clinic_addr = `آدرس گلبهار چهار باغ 4 نبش ياس 14`
		clinic_lname = `آزمايشگاه تشخيص طبي درمانگاه محب مهر`

		server_name = `paziresh-pc\tebpardaz`
		sql_user = `sa`
		sql_pass = `AAAaaa.`
		database_name = `tpcms1`
		cms_client_server = `\\paziresh-pc\g\cms_client`
		cms_backup = `\\paziresh-pc\g\backup`

	case 117:
		clinicx_name = `درمانگاه شبانه روزي حجتي`
		clinic_name = `درمانگاه شبانه روزي حجتي`
		clinic_addr = `آدرس مشهد خيابان شهيد کشوري`
		clinic_lname = `آزمايشگاه تشخيص طبي درمانگاه حجتي`

		server_name = `DESKTOP-7JG4SU3\TebPardaz`
		sql_user = `sa`
		sql_pass = `AAAaaa.`
		database_name = `tpcmsx2`
		cms_client_server = `\\DESKTOP-7JG4SU3\e\cms_client`
		cms_backup = `\\DESKTOP-7JG4SU3\e\backup`

	case 118:
		clinicx_name = `درمانگاه شبانه روزي معراج`
		clinic_name = `درمانگاه شبانه روزي معراج`
		clinic_addr = `آدرس بلوار فردوسي ميدان معراج`
		clinic_lname = `آزمايشگاه تشخيص طبي و آسيب شناسي درمانگاه معراج`

		server_name = `meraj-pc`
		database_name = `tpcmsx2`
		sql_user = `sa`
		sql_pass = `AAAaaa.`
		cms_client_server = `\\meraj-pc\d\cms_client`

	case 119:
		clinicx_name = `دارالشفاي موقوفه امام صادق(ع)`
		clinic_name = `دارالشفاي موقوفه امام صادق(ع)`
		clinic_addr = `آدرس مشهد کاشاني 6 بين نوغان 10 و 12`
		clinic_lname = `دارالشفاي موقوفه امام صادق(ع)`

		server_name = `192.168.1.5`
		sql_user = `sb`
		sql_pass = `AAAaaa.`
		database_name = `tpcms1401`
		cms_client_server = `\\192.168.1.5\f\cms_client`
		cms_backup = `\\192.168.1.5\f\backup`

	case 120:
		clinicx_name = `راديولوژي و سونوگرافي طوس`
		clinic_name = `راديولوژي و سونوگرافي طوس`
		clinic_addr = `آدرس چناران`
		clinic_lname = `راديولوژي و سونوگرافي طوس`

		server_name = `iran-pc`
		sql_user = `sa`
		sql_pass = `AAAaaa.`
		database_name = `tprad`
		cms_client_server = `\\iran-pc\d\cms_client`
		cms_backup = `\\iran-pc\d\backup`

	case 121:
		clinicx_name = `درمانگاه شبانه روزي رضوان`
		clinic_name = `درمانگاه شبانه روزي رضوان`
		clinic_addr = `آدرس مشهد - شهرک رضويه تلفن 33224689`
		clinic_lname = `آزمايشگاه تشخيص طبي درمانگاه رضوان`

		server_name = `paziresh-pc\tebpardaz`
		database_name = `tpcmsx2`
		sql_user = `sa`
		sql_pass = `AAAaaa.`
		cms_client_server = `\\paziresh-pc\d\cms_client`
		cms_backup = `\\paziresh-pc\d\backup`

	case 122:
		clinicx_name = `درمانگاه شبانه روزي بعثت`
		clinic_name = `درمانگاه شبانه روزي بعثت`
		clinic_addr = `آدرس مشهد - بلوار رستمي`
		clinic_lname = `آزمايشگاه تشخيص طبي بعثت`

		server_name = `paziresh-pc\tebpardaz`
		database_name = `tpcmsx2`
		sql_user = `sa`
		sql_pass = `AAAaaa.`
		cms_client_server = `\\paziresh-pc\d\cms_client`
		cms_backup = `\\paziresh-pc\d\backup`

	case 123:
		clinicx_name = `درمانگاه خيريه سيدالشهدا (ع)`
		clinic_name = `درمانگاه خيريه سيدالشهدا (ع)`
		clinic_lname = `آزمايشگاه تشخيص طبي خيريه سيدالشهدا (ع)`
		clinic_addr = `آدرس جاده سيمان رسالت 79`

		server_name = `server-pc`
		sql_user = `sa`
		sql_pass = `AAAaaa.`
		database_name = `tpcms1402`
		cms_client_server = `\\server-pc\d\cms_client`

	case 124:
		clinicx_name = `درمانگاه باب الحوائج`
		clinic_name = `درمانگاه باب الحوائج`
		clinic_lname = `آزمايشگاه تشخيص طبي باب الحوائج`
		clinic_addr = `آدرس شهرک شهيد رجايي چهارراه مهريز`

		server_name = `server-pc`
		sql_user = `sa`
		sql_pass = `123`
		database_name = `tpcms1402`
		cms_client_server = `\\server-pc\d\cms_client`

	case 125:
		clinicx_name = `درمانگاه ولايت قوچان`
		clinic_name = `درمانگاه ولايت قوچان`
		clinic_lname = `آزمايشگاه تشخيص طبي ولايت قوچان`
		clinic_addr = `آدرس قوچان`

		server_name = `winserver`
		sql_user = `sa`
		sql_pass = `AAAaaa.`
		database_name = `tpcms1402`
		cms_client_server = `\\winserver\e\cms_client`

	case 126:
		clinicx_name = `درمانگاه رازي`
		clinic_name = `درمانگاه رازي`
		clinic_lname = `آزمايشگاه تشخيص طبي رازي`
		clinic_addr = `آدرس مشهد شاهرخ شمالي`

		server_name = `server-pc`
		sql_user = `sa`
		sql_pass = `AAAaaa.`
		database_name = `tpcms1402`
		cms_client_server = `\\server-pc\d\cms_client`

	case 127:
		clinic_name = `مطب دندانپزشکي خانم دکتر اميني`
		clinic_addr = `آدرس :مشهد - بلوار هاشميه`

		server_name = `paziresh-pc\tebpardaz`
		sql_user = `sa`
		sql_pass = `AAAaaa.`
		database_name = `tpcmsx2`
		cms_client_server = `\\paziresh-pc\e\cms_client`

	case 128:
		clinicx_name = `درمانگاه شبانه روزي شهيد باهنر`
		clinic_name = `درمانگاه شبانه روزي شهيد باهنر`
		clinic_addr = `آدرس مشهد - شهرک شهيد باهنر `
		clinic_lname = `آزمايشگاه تشخيص طبي شهيد باهنر`

		server_name = `paziresh-pc\tebpardaz`
		database_name = `tpcmsx2`
		sql_user = `sa`
		sql_pass = `AAAaaa.`
		cms_client_server = `\\paziresh-pc\d\cms_client`
		cms_backup = `\\paziresh-pc\d\backup`

	case 129:
		clinicx_name = `درمانگاه شبانه روزي نورالزمان`
		clinic_name = `درمانگاه شبانه روزي نورالزمان`
		clinic_addr = `آدرس مشهد - خواجه ربيع بلوار بهمن بين بهمن 6 و 8`
		clinic_lname = `آزمايشگاه تشخيص طبي نورالزمان`

		server_name = `paziresh-pc`
		database_name = `tpcms1402`
		sql_user = `sa`
		sql_pass = `AAAaaa.`
		cms_client_server = `\\paziresh-pc\d\cms_client`
		cms_backup = `\\paziresh-pc\d\backup`

	case 130:
		clinicx_name = `درمانگاه شبانه روزي سپيده سلامت`
		clinic_name = `درمانگاه شبانه روزي سپيده سلامت`
		clinic_addr = `آدرس مشهد - خواجه ربيع بلوار بهمن بين بهمن 6 و 8`
		clinic_lname = `آزمايشگاه تشخيص طبي سپيده سلامت`

		server_name = `computeryazdan`
		database_name = `tpcms1402`
		sql_user = `sa`
		sql_pass = `AAAaaa.`
		cms_client_server = `\\computeryazdan\d\cms_client`
		cms_backup = `\\computeryazdan\d\backup`

	case 131:
		clinicx_name = `درمانگاه خيريه المنتظر`
		clinic_name = `درمانگاه خيريه المنتظر`
		clinic_addr = `آدرس مشهد - بلوار سازمان آ بعد از مجتمع تابان `
		clinic_lname = `آزمايشگاه تشخيص طبي خيريه المنتظر `

		server_name = `server-pc`
		database_name = `tpcms1402`
		sql_user = `sa`
		sql_pass = `AAAaaa.`
		cms_client_server = `\\server-pc\d\cms_client`
		cms_backup = `\\server-pc\d\backup`

	case 132:
		clinicx_name = `درمانگاه خيريه امام حسن عسکري`
		clinic_name = `درمانگاه خيريه امام حسن عسکري`
		clinic_addr = `آدرس مشهد-مهرآباد بين مهرآباد 8 و10 `
		clinic_lname = `آزمايشگاه تشخيص طبي خيريه امام حسن عسکري `
		server_name = `server00`
		database_name = `tpcmsx2`
		sql_user = `sa`
		sql_pass = `AAAaaa.`
		cms_client_server = `\\server00\d\cms_client`
		cms_backup = `\\server00\d\backup`
	default:
		clinicx_name = `درمانگاه شبانه روزي خيريه امام حسن ع`
	}
	*ClinicNames = clinicx_name
	database_name = LastPeriod(server_name, sql_user, sql_pass)
	connString := fmt.Sprintf("server=%s;user id=%s;password=%s;database=%s;port=%d;encrypt=disable",
		server_name, sql_user, sql_pass, database_name, 1433)

	// ClinicNames = clinicx_name

	c := clinic_addr + "," + clinic_name + "," + clinic_lname + "," + cms_client_server + "," + cms_backup
	return clinicx_name, connString, c
}

// LastPeriod به دیتابیس cmsdoreh وصل می‌شود و نام دیتابیس دوره فعال (dactive=1) را برمی‌گرداند.
func LastPeriod(server_name string, sql_user string, sql_pass string) string {

	db, err := sql.Open("mssql", fmt.Sprintf("server=%s;user id=%s;password=%s;database=%s;port=%d;encrypt=disable",
		server_name, sql_user, sql_pass, "cmsdoreh", 1433))
	if err != nil {
		panic(err)
	}

	defer db.Close()
	var LastDoreh string
	// دوره کاری فعال CMS؛ نام دیتابیس واقعی نوبت‌دهی از اینجا خوانده می‌شود
	err = db.QueryRow("select ddoreh from cmsdoreh where dactive = 1").Scan(&LastDoreh)
	if err != nil {
		panic(err)
	}

	return LastDoreh

}
