package utils

import "golang.org/x/sys/windows"

func IsAdmin() bool {
	var sid *windows.SID
	_ = windows.AllocateAndInitializeSid(
		&windows.SECURITY_NT_AUTHORITY, 2,
		windows.SECURITY_BUILTIN_DOMAIN_RID,
		windows.DOMAIN_ALIAS_RID_ADMINS,
		0, 0, 0, 0, 0, 0, &sid,
	)
	defer windows.FreeSid(sid)

	var tok windows.Token
	if windows.OpenProcessToken(windows.CurrentProcess(), windows.TOKEN_QUERY, &tok) != nil {
		return false
	}
	defer tok.Close()

	ok, _ := tok.IsMember(sid)
	return ok
}
