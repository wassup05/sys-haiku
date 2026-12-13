package unix

import (
	"unsafe"
	"errors"
)

//sys	IsComputerOn() 				(n int, err error)
//sys	Shutdown()    				(err error)
//sys	Dup2(oldfd int, newfd int) 	(err error)
//sys	Pselect(nfd int, r *FdSet, w *FdSet, e *FdSet, timeout *Timespec, sigmask *Sigset_t) (n int, err error) = SYS_SELECT
//sys	Ioctl(fd int, req uint, buffer uintptr, length uintptr) (err error)
//sys	Kill(thread_id int, sig syscall.Signal) (err error) = SYS_SEND_SIGNAL
//sys	GetProcessInfo(pid int, which ProcessInfo) (rpid int, err error) = SYS_PROCESS_INFO
//sys	Mkfifoat(dirfd int, path string, mode uint32) (err error) = SYS_CREATE_FIFO
//sys	Flock(fd int, how int) (err error)
//sys	Close(fd int) (err error)

//sys	openat(dirfd int, path string, mode int, perm uint32) (fd int, err error) = SYS_OPEN
//sys	pread(fd int, offset int64, b uintptr, length uintptr) (n int, err error) = SYS_READ

func Syscall(trap, a1, a2, a3 uintptr) (r1, r2, err uintptr)
func Syscall6(trap, a1, a2, a3, a4, a5, a6 uintptr) (r1, r2, err uintptr)
func RawSyscall(trap, a1, a2, a3 uintptr) (r1, r2, err uintptr)

func Open(path string, mode int, perm uint32) (fd int, err error) {
	return openat(AT_FDCWD, path, mode, perm)	
}

func Select(nfd int, r *FdSet, w *FdSet, e *FdSet, timeout *Timeval) (n int, err error) {
	var ts Timespec
	if timeout != nil {
		// TODO: Investigate why Timeval has a 32 bit Usec field
		ts = Timespec{Sec: timeout.Sec, Nsec: int64(timeout.Usec * 1000)}
	}
	return Pselect(nfd, r, w, e, &ts, nil)
}

const (
	TCGETS = TCGETA
	TCSETS = TCSETA
	TCSETSW = TCSADRAIN
)

// TODO: Haiku uses uint32_t for req but unix seems to takes uint
func IoctlGetWinsize(fd int, req uint) (*Winsize, error){
	var ws Winsize
	err := Ioctl(fd, req, uintptr(unsafe.Pointer(&ws)), uintptr(unsafe.Sizeof(ws)))

	return &ws, err
}

func IoctlGetTermios(fd int, req uint) (*Termios, error) {
	var ts Termios

	err := Ioctl(fd, req, uintptr(unsafe.Pointer(&ts)), uintptr(unsafe.Sizeof(ts)))

	return &ts, err
}

func IoctlSetTermios(fd int, req uint, value *Termios) error {
	return Ioctl(fd, req, uintptr(unsafe.Pointer(&value)), uintptr(unsafe.Sizeof(*value)))
}

func IoctlGetInt(fd int, req uint) (int, error) {
	value := 0
	err := Ioctl(fd, req, uintptr(unsafe.Pointer(&value)), uintptr(unsafe.Sizeof(value)))

	return value, err
}

func IoctlSetInt(fd int, req uint, value int) error {
	return Ioctl(fd, req, uintptr(value), uintptr(unsafe.Sizeof(value)))
}

func IoctlSetPointerInt(fd int, req uint, value int) error {
	return Ioctl(fd, req, uintptr(unsafe.Pointer(&value)), uintptr(unsafe.Sizeof(value)))
}

func NsecToTimeval(nsec int64) Timeval {
	usec := nsec % 1e9 / 1e3
	sec := nsec / 1e9

	if usec < 0 {
		usec += 1e6
		sec--
	}

	return Timeval{Sec: sec, Usec: int32(usec)}
}

type ProcessInfo int

const (
	SessionID ProcessInfo = iota
	GroupID
	ParentID
)

func Getpgid(pid int) (pgid int, err error){
	return GetProcessInfo(pid, GroupID)
}

func Getpgrp() (pid int) {
	pid, _ = Getpgid(0)
	return
}

func Mkfifo(path string, mode uint32) error {
	return Mkfifoat(AT_FDCWD, path, mode)
}

func Pread(fd int, p []byte, offset int64) (n int, err error) {
	if len(p) == 0 {
		n = 0
		err = errors.New("Empty buffer!")
		return
	}
	
	return pread(fd, offset, uintptr(unsafe.Pointer(&p[0])), uintptr(len(p)))
}

func Read(fd int, p []byte) (n int, err error) {
	return Pread(fd, p, -1)
}

// FdSet methods

func (fds *FdSet) Set(fd int){
	fds.Bits[fd / NFDBITS] |= (1 << (fd % NFDBITS))
}

func (fds *FdSet) IsSet(fd int) bool {
	return fds.Bits[fd / NFDBITS] & (1 << (fd % NFDBITS)) != 0
}

func (fds *FdSet) Zero(){
	clear(fds.Bits[:])
}

func (fds *FdSet) Clear(fd int){
	fds.Bits[fd / NFDBITS] &= (^(1 << (fd % NFDBITS)))
}
