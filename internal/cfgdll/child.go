package cfgdll

import (
	"encoding/json"
	"io"
)

// ChildCommand نام فرمان داخلی است که عامل با آن خودش را به‌عنوان فرایند فرزند اجرا می‌کند.
const ChildCommand = "cfgdll-child"

// childReply پاسخ فرایند فرزند است. متن خطا فارسی است و محتوای تنظیمات را ندارد.
type childReply struct {
	Info  *wireInfo `json:"info,omitempty"`
	Error string    `json:"error,omitempty"`
}

// RunChild داخل فرایند فرزند اجرا می‌شود: DLL را بار می‌کند، cfg را می‌خواند و پاسخ را در out می‌نویسد.
// خروجی عددی کد خروج فرایند است. پس از این تابع، فرایند باید فوراً بسته شود.
func RunChild(args []string, out io.Writer) int {
	reply := childReply{}
	if len(args) != 2 {
		reply.Error = "ورودی فرایند خواندن تنظیمات نادرست است"
	} else if info, err := readInProcess(args[0], args[1]); err != nil {
		reply.Error = err.Error()
	} else {
		reply.Info = &info
	}
	if err := json.NewEncoder(out).Encode(reply); err != nil {
		return 1
	}
	return 0
}

// readInProcess مراحل خواندن را پشت سر هم انجام می‌دهد: DLL، تبدیل CP1256، برداشتن فیلدها.
func readInProcess(dllPath, cfgPath string) (wireInfo, error) {
	raw, err := callDLL(dllPath, cfgPath)
	if err != nil {
		return wireInfo{}, err
	}
	text, err := decodeCP1256(raw)
	if err != nil {
		return wireInfo{}, err
	}
	return parseConfig(text)
}
