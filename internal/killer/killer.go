//go:build windows

// internal/killer/killer.go
package killer

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/svc"
	"golang.org/x/sys/windows/svc/mgr"
)

var (
	// kernel32
	modKernel32              = windows.NewLazySystemDLL("kernel32.dll")
	procCreateToolhelp32Snap = modKernel32.NewProc("CreateToolhelp32Snapshot")
	procProcess32FirstW      = modKernel32.NewProc("Process32FirstW")
	procProcess32NextW       = modKernel32.NewProc("Process32NextW")
	procOpenProcess          = modKernel32.NewProc("OpenProcess")
	procQueryFullImageNameW  = modKernel32.NewProc("QueryFullProcessImageNameW")
	procTerminateProcess     = modKernel32.NewProc("TerminateProcess")
	procCloseHandle          = modKernel32.NewProc("CloseHandle")

	// Restart Manager
	modRstrtmgr        = windows.NewLazySystemDLL("rstrtmgr.dll")
	procRmStartSession = modRstrtmgr.NewProc("RmStartSession")
	procRmRegisterRes  = modRstrtmgr.NewProc("RmRegisterResources")
	procRmGetList      = modRstrtmgr.NewProc("RmGetList")
	procRmShutdown     = modRstrtmgr.NewProc("RmShutdown")
	procRmEndSession   = modRstrtmgr.NewProc("RmEndSession")
)

const (
	// Toolhelp flags
	TH32CS_SNAPPROCESS = 0x00000002

	// OpenProcess access rights
	PROCESS_QUERY_LIMITED_INFORMATION = 0x1000
	PROCESS_TERMINATE                 = 0x0001

	// Restart Manager constants
	ERROR_MORE_DATA       = 234
	RM_SESSION_KEY_CCH    = 32
	RM_REBOOT_REASON_NONE = 0
	RmForceShutdown       = 0x1
)

// PROCESSENTRY32W
type processEntry32 struct {
	Size            uint32
	CntUsage        uint32
	ProcessID       uint32
	DefaultHeapID   uintptr
	ModuleID        uint32
	CntThreads      uint32
	ParentProcessID uint32
	PriClassBase    int32
	Flags           uint32
	ExeFile         [260]uint16
}

func utf16FixedToString(w [260]uint16) string {
	return windows.UTF16ToString(w[:])
}

// ---- Privilege helper ----

func enableSeDebugPrivilege() {
	var hToken windows.Token
	if err := windows.OpenProcessToken(windows.CurrentProcess(), windows.TOKEN_ADJUST_PRIVILEGES|windows.TOKEN_QUERY, &hToken); err != nil {
		return
	}
	defer hToken.Close()

	var luid windows.LUID
	if err := windows.LookupPrivilegeValue(nil, windows.StringToUTF16Ptr("SeDebugPrivilege"), &luid); err != nil {
		return
	}

	tp := windows.Tokenprivileges{
		PrivilegeCount: 1,
		Privileges: [1]windows.LUIDAndAttributes{
			{
				Luid:       luid,
				Attributes: windows.SE_PRIVILEGE_ENABLED,
			},
		},
	}
	windows.AdjustTokenPrivileges(hToken, false, &tp, uint32(unsafe.Sizeof(tp)), nil, nil)
}

// ---- Process helpers ----

func snapshotProcesses() ([]processEntry32, error) {
	h, _, err := procCreateToolhelp32Snap.Call(TH32CS_SNAPPROCESS, 0)
	if h == uintptr(syscall.InvalidHandle) || h == 0 {
		return nil, err
	}
	defer procCloseHandle.Call(h)

	var list []processEntry32
	var pe processEntry32
	pe.Size = uint32(unsafe.Sizeof(pe))

	r1, _, e1 := procProcess32FirstW.Call(h, uintptr(unsafe.Pointer(&pe)))
	if r1 == 0 {
		return nil, e1
	}
	for {
		list = append(list, pe)
		r1, _, _ = procProcess32NextW.Call(h, uintptr(unsafe.Pointer(&pe)))
		if r1 == 0 {
			break
		}
	}
	return list, nil
}

func queryProcessImagePath(pid uint32) (string, error) {
	h, _, err := procOpenProcess.Call(PROCESS_QUERY_LIMITED_INFORMATION, 0, uintptr(pid))
	if h == 0 {
		return "", err
	}
	defer procCloseHandle.Call(h)

	buf := make([]uint16, 32768)
	size := uint32(len(buf))
	r1, _, e1 := procQueryFullImageNameW.Call(h, 0, uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&size)))
	if r1 == 0 {
		return "", e1
	}
	return windows.UTF16ToString(buf[:size]), nil
}

func findPIDsByPath(appPath string) ([]uint32, map[uint32]uint32, error) {
	abs, _ := filepath.Abs(appPath)
	target := strings.ToLower(filepath.Clean(abs))

	procs, err := snapshotProcesses()
	if err != nil {
		return nil, nil, err
	}

	var pids []uint32
	parent := make(map[uint32]uint32)
	for _, pe := range procs {
		parent[pe.ProcessID] = pe.ParentProcessID

		img, err := queryProcessImagePath(pe.ProcessID)
		if err != nil || img == "" {
			continue
		}
		img = strings.ToLower(filepath.Clean(img))
		if img == target {
			pids = append(pids, pe.ProcessID)
		}
	}
	return pids, parent, nil
}

func expandProcessTree(roots []uint32, parent map[uint32]uint32) []uint32 {
	set := make(map[uint32]struct{})
	for _, r := range roots {
		set[r] = struct{}{}
	}
	changed := true
	for changed {
		changed = false
		for pid, ppid := range parent {
			if _, ok := set[ppid]; ok {
				if _, exists := set[pid]; !exists {
					set[pid] = struct{}{}
					changed = true
				}
			}
		}
	}
	out := make([]uint32, 0, len(set))
	for pid := range set {
		out = append(out, pid)
	}
	return out
}

func terminatePID(pid uint32) error {
	h, _, err := procOpenProcess.Call(PROCESS_TERMINATE, 0, uintptr(pid))
	if h == 0 {
		return err
	}
	defer procCloseHandle.Call(h)

	r1, _, e1 := procTerminateProcess.Call(h, 1)
	if r1 == 0 {
		return e1
	}
	return nil
}

// ---- Windows Service helper ----

func stopServiceIfBinaryMatches(appPath string) error {
	m, err := mgr.Connect()
	if err != nil {
		return nil // kritik değil; best-effort
	}
	defer m.Disconnect()

	services, err := m.ListServices()
	if err != nil {
		return nil
	}

	lc := strings.ToLower
	target := lc(filepath.Clean(appPath))

	for _, name := range services {
		srv, err := m.OpenService(name)
		if err != nil {
			continue
		}

		cfg, err := srv.Config()
		if err != nil {
			srv.Close()
			continue
		}

		bin := lc(filepath.Clean(cfg.BinaryPathName))
		// BinaryPathName çoğunlukla: "C:\path\app.exe" -arg
		if strings.Contains(bin, ".exe") {
			if idx := strings.Index(bin, ".exe"); idx != -1 {
				bin = bin[:idx+4]
			}
		}
		bin = strings.Trim(bin, `" `)

		if bin == target {
			// zaten durmuş olabilir
			if st, err := srv.Query(); err == nil && st.State == svc.Stopped {
				srv.Close()
				continue
			}
			// Durdurma isteği
			_, _ = srv.Control(svc.Stop)
			// Durana kadar bekle (maks ~10 sn)
			for i := 0; i < 40; i++ {
				st, _ := srv.Query()
				if st.State == svc.Stopped {
					break
				}
				time.Sleep(250 * time.Millisecond)
			}
		}

		srv.Close()
	}
	return nil
}

// ---- Restart Manager (best-effort dosya kilidi kapatma) ----

func rmStartSession() (uint32, error) {
	var handle uint32
	key := make([]uint16, RM_SESSION_KEY_CCH)
	r1, _, e1 := procRmStartSession.Call(uintptr(unsafe.Pointer(&handle)), 0, uintptr(unsafe.Pointer(&key[0])))
	if r1 != 0 {
		return 0, e1
	}
	return handle, nil
}

func rmRegisterFiles(handle uint32, files []string) error {
	if len(files) == 0 {
		return nil
	}
	ptrs := make([]*uint16, len(files))
	for i, f := range files {
		u, _ := windows.UTF16PtrFromString(f)
		ptrs[i] = u
	}
	r1, _, e1 := procRmRegisterRes.Call(
		uintptr(handle),
		uintptr(len(files)), uintptr(unsafe.Pointer(&ptrs[0])),
		0, 0, // applications
		0, 0, // services
	)
	if r1 != 0 {
		return e1
	}
	return nil
}

func rmShutdown(handle uint32) error {
	r1, _, e1 := procRmShutdown.Call(uintptr(handle), RmForceShutdown, RM_REBOOT_REASON_NONE)
	if r1 != 0 {
		return e1
	}
	return nil
}

func rmEndSession(handle uint32) {
	_, _, _ = procRmEndSession.Call(uintptr(handle))
}

// CloseAppsLockingPath: Verilen yolu kilitleyen uygulamalara kapan çağrısı yapar (best-effort).
func CloseAppsLockingPath(path string) {
	handle, err := rmStartSession()
	if err != nil || handle == 0 {
		return
	}
	defer rmEndSession(handle)

	_ = rmRegisterFiles(handle, []string{path})
	// Listeyi çekmek şart değil; doğrudan shutdown isteği gönderebiliriz.
	// (İsteyen RmGetList ile PID listesi de alıp loglayabilir)
	_, _, _ = procRmGetList.Call(uintptr(handle), 0, 0, 0, 0, 0)
	_ = rmShutdown(handle)
}

// ---- Public API ----

// EnsureProcessStoppedByPath
//  1. Eşleşen bir Windows Servisi varsa durdurur,
//  2. alsoCloseFileLocks=true ise Restart Manager ile dosya kilitlerini kapattırmayı dener,
//  3. EXE tam yolu eşleşen tüm süreçleri bulur,
//  4. Çocuk süreçleri de kapsayacak şekilde sonlandırır,
//  5. Doğrular (bekler), yine de kalan varsa hata döndürür.
func EnsureProcessStoppedByPath(appPath string, alsoCloseFileLocks bool) error {
	if strings.TrimSpace(appPath) == "" {
		return errors.New("appPath empty")
	}

	full, err := filepath.Abs(appPath)
	if err != nil {
		return err
	}
	full = filepath.Clean(full)

	// Servis ise durdur (best-effort)
	_ = stopServiceIfBinaryMatches(full)

	// Dosya kilitleri varsa kapattırmayı dene (best-effort)
	if alsoCloseFileLocks {
		CloseAppsLockingPath(full)
		time.Sleep(500 * time.Millisecond)
	}

	// Zor süreçler için SeDebugPrivilege aç
	enableSeDebugPrivilege()

	// EXE tam yoluna sahip PIDs
	rootPIDs, parentMap, err := findPIDsByPath(full)
	if err != nil {
		return err
	}
	if len(rootPIDs) == 0 {
		return nil // zaten çalışmıyor
	}

	// Tüm ağaç
	allPIDs := expandProcessTree(rootPIDs, parentMap)

	// Birkaç geçişte sonlandırma (önce çocuklar muhtemelen kapanır)
	for pass := 0; pass < 3; pass++ {
		for _, pid := range allPIDs {
			_ = terminatePID(pid)
		}
		time.Sleep(200 * time.Millisecond)
	}

	// Doğrulama: hâlâ çalışan kaldı mı?
	for i := 0; i < 25; i++ { // ~5 sn
		left, _, _ := findPIDsByPath(full)
		if len(left) == 0 {
			return nil
		}
		time.Sleep(200 * time.Millisecond)
	}

	return fmt.Errorf("some instances still running for %s", full)
}
