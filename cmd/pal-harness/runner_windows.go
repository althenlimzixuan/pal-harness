package main

import (
	"fmt"
	"syscall"
	"time"
	"unsafe"
)

var (
	netapi32             = syscall.NewLazyDLL("netapi32.dll")
	procNetUserGetInfo   = netapi32.NewProc("NetUserGetInfo")
	procNetUserModalsGet = netapi32.NewProc("NetUserModalsGet")
	procNetApiBufferFree = netapi32.NewProc("NetApiBufferFree")
)

// userInfo1 is USER_INFO_1.
type userInfo1 struct {
	name        *uint16
	password    *uint16
	passwordAge uint32 // seconds since the password was last changed
	priv        uint32
	homeDir     *uint16
	comment     *uint16
	flags       uint32
	scriptPath  *uint16
}

// userModalsInfo0 is USER_MODALS_INFO_0.
type userModalsInfo0 struct {
	minPasswdLen    uint32
	maxPasswdAge    uint32 // seconds; timeqForever when passwords never expire
	minPasswdAge    uint32
	forceLogoff     uint32
	passwordHistLen uint32
}

const (
	ufDontExpirePasswd = 0x10000
	timeqForever       = 0xFFFFFFFF
)

// localPasswordInfo reads when a local account's password expires: its age and flags from
// NetUserGetInfo, and this PC's maximum password age from NetUserModalsGet.
func localPasswordInfo(user string) (runnerPw, error) {
	for _, p := range []*syscall.LazyProc{procNetUserGetInfo, procNetUserModalsGet, procNetApiBufferFree} {
		if err := p.Find(); err != nil {
			return runnerPw{}, err
		}
	}
	name, err := syscall.UTF16PtrFromString(user)
	if err != nil {
		return runnerPw{}, err
	}
	var buf *byte
	if r, _, _ := procNetUserGetInfo.Call(0, uintptr(unsafe.Pointer(name)), 1, uintptr(unsafe.Pointer(&buf))); r != 0 {
		return runnerPw{}, fmt.Errorf("NetUserGetInfo returned %d", r)
	}
	info := *(*userInfo1)(unsafe.Pointer(buf))
	procNetApiBufferFree.Call(uintptr(unsafe.Pointer(buf)))

	buf = nil
	if r, _, _ := procNetUserModalsGet.Call(0, 0, uintptr(unsafe.Pointer(&buf))); r != 0 {
		return runnerPw{}, fmt.Errorf("NetUserModalsGet returned %d", r)
	}
	modals := *(*userModalsInfo0)(unsafe.Pointer(buf))
	procNetApiBufferFree.Call(uintptr(unsafe.Pointer(buf)))

	if info.flags&ufDontExpirePasswd != 0 || modals.maxPasswdAge == timeqForever {
		return runnerPw{Never: true}, nil
	}
	age := time.Duration(info.passwordAge) * time.Second
	limit := time.Duration(modals.maxPasswdAge) * time.Second
	return runnerPw{Expires: runnerNow().Add(limit - age)}, nil
}
