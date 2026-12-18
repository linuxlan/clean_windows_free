package main

import "errors"

const adminChild = "--jingpan-admin"

var (
	errCancelled     = errors.New("已取消授权，继续使用普通模式")
	errDifferentUser = errors.New("管理员账号与当前账号不同，已保留原账号的普通模式")
)

// Keep the original process usable until the elevated window is ready.
// The child marker alone never confers any privileges.
func startAccess(admin, child bool, request func() error) (exit bool, note string) {
	if child {
		return !admin, ""
	}
	if admin {
		return false, ""
	}
	err := request()
	if err == nil {
		return true, ""
	}
	return false, accessNote(err)
}

func accessNote(err error) string {
	switch {
	case errors.Is(err, errCancelled):
		return errCancelled.Error()
	case errors.Is(err, errDifferentUser):
		return errDifferentUser.Error()
	default:
		return "管理员模式未能启动，已继续使用普通模式"
	}
}
