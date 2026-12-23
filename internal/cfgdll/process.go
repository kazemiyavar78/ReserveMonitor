package cfgdll

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const (
	// DLLName نام ثابت DLL در پوشه برنامه CMS است.
	DLLName = "gohttp.dll"
	// CFGName نام ثابت فایل تنظیمات در پوشه برنامه CMS است.
	CFGName = "cms.cfg"
	// cfgBackupName نسخه قبلی cfg است. خود برنامه CMS هم اگر cms.cfg باز نشود از آن می‌خواند.
	cfgBackupName = CFGName + ".bak"

	childTimeout  = 30 * time.Second
	pairAttempts  = 3
	pairRetryWait = 2 * time.Second
)

// ProcessLoader برای هر خواندن، کپی تازه و یک فرایند فرزند می‌سازد.
type ProcessLoader struct {
	run  func(ctx context.Context, dllPath, cfgPath string) (CenterInfo, error)
	wait time.Duration
}

// NewProcessLoader خواننده‌ای می‌سازد که همین فایل اجرایی را به‌عنوان فرزند صدا می‌زند.
func NewProcessLoader() *ProcessLoader {
	return &ProcessLoader{run: runChildProcess, wait: pairRetryWait}
}

// Load کپی dll و cfg را می‌خواند. اگر خواندن شکست بخورد چند بار با کپی تازه تکرار می‌شود،
// چون ممکن است بروزرسانی CMS هم‌زمان در حال عوض کردن همین دو فایل باشد.
// در پایان مثل خود CMS، نسخه قبلی cfg هم امتحان می‌شود.
func (l *ProcessLoader) Load(ctx context.Context, cmsDir string) (CenterInfo, error) {
	var firstErr error
	for i := 0; i < pairAttempts; i++ {
		if i > 0 {
			select {
			case <-ctx.Done():
				return CenterInfo{}, ctx.Err()
			case <-time.After(l.wait):
			}
		}
		info, err := l.loadCopy(ctx, cmsDir, CFGName)
		if err == nil {
			return info, nil
		}
		if firstErr == nil {
			firstErr = err
		}
		if ctx.Err() != nil || errors.Is(err, os.ErrNotExist) {
			break
		}
	}
	if ctx.Err() == nil {
		if info, err := l.loadCopy(ctx, cmsDir, cfgBackupName); err == nil {
			return info, nil
		}
	}
	return CenterInfo{}, firstErr
}

// loadCopy جفت فایل را در یک پوشه موقت کپی و پس از خواندن پاک می‌کند
// تا فایل اصلی قفل نشود و بروزرسانی CMS گیر نکند.
func (l *ProcessLoader) loadCopy(ctx context.Context, cmsDir, cfgName string) (info CenterInfo, err error) {
	dir, err := os.MkdirTemp("", "organcontroll-cfg-")
	if err != nil {
		return CenterInfo{}, fmt.Errorf("ساخت پوشه موقت ناموفق بود: %w", err)
	}
	defer func() {
		if rmErr := os.RemoveAll(dir); rmErr != nil && err == nil {
			err = fmt.Errorf("پاک کردن کپی موقت ناموفق بود: %w", rmErr)
		}
	}()
	dllCopy := filepath.Join(dir, DLLName)
	cfgCopy := filepath.Join(dir, CFGName)
	if err := copyFile(filepath.Join(cmsDir, DLLName), dllCopy); err != nil {
		return CenterInfo{}, fmt.Errorf("کپی %s ناموفق بود: %w", DLLName, err)
	}
	if err := copyFile(filepath.Join(cmsDir, cfgName), cfgCopy); err != nil {
		return CenterInfo{}, fmt.Errorf("کپی %s ناموفق بود: %w", cfgName, err)
	}
	return l.run(ctx, dllCopy, cfgCopy)
}

// copyFile فایل را کامل کپی می‌کند و خطای بستن فایل مقصد را هم گزارش می‌دهد.
func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

// runChildProcess همین برنامه را با ChildCommand اجرا می‌کند و پاسخ را از خروجی آن می‌خواند.
func runChildProcess(ctx context.Context, dllPath, cfgPath string) (CenterInfo, error) {
	exe, err := os.Executable()
	if err != nil {
		return CenterInfo{}, fmt.Errorf("مسیر برنامه عامل پیدا نشد: %w", err)
	}
	ctx, cancel := context.WithTimeout(ctx, childTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, exe, ChildCommand, dllPath, cfgPath)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return CenterInfo{}, errors.New("خواندن تنظیمات در زمان مجاز تمام نشد")
		}
		// فقط خط اول می‌آید: دلیل سقوط را می‌گوید و خروجی کامل فرزند لاگ نمی‌شود.
		return CenterInfo{}, fmt.Errorf("فرایند خواندن تنظیمات بسته شد (%w): %s", err, firstLine(stderr.String()))
	}
	return parseReply(stdout.Bytes())
}

// parseReply پاسخ فرزند را به نتیجه یا خطای قابل نمایش تبدیل می‌کند.
func parseReply(raw []byte) (CenterInfo, error) {
	var reply childReply
	if err := json.Unmarshal(raw, &reply); err != nil {
		return CenterInfo{}, errors.New("پاسخ فرایند خواندن تنظیمات نامعتبر است")
	}
	if reply.Error != "" {
		return CenterInfo{}, errors.New(reply.Error)
	}
	if reply.Info == nil {
		return CenterInfo{}, errors.New("پاسخ فرایند خواندن تنظیمات خالی است")
	}
	return reply.Info.info(), nil
}

// firstLine خط اول متن را با طول محدود برمی‌گرداند تا لاگ کوتاه بماند.
func firstLine(s string) string {
	s, _, _ = strings.Cut(strings.TrimSpace(s), "\n")
	if r := []rune(s); len(r) > 200 {
		s = string(r[:200])
	}
	return strings.TrimSpace(s)
}
