package ups

import (
	"fmt"
	"os"
	"runtime"
	"syscall"
	"time"
	"unsafe"
)

const (
	i2cDevice  = "/dev/i2c-1"
	upsAddress = 0x2d

	ioctlI2CRdwr = 0x0707
	i2cFlagRead  = 0x0001

	i2cReadAttempts = 3
	i2cRetryDelay   = 150 * time.Millisecond
)

// i2cMsg and i2cRdwr mirror struct i2c_msg and struct i2c_rdwr_ioctl_data from linux/i2c.h.
type i2cMsg struct {
	addr  uint16
	flags uint16
	len   uint16
	buf   *byte
}

type i2cRdwr struct {
	msgs  *i2cMsg
	nmsgs uint32
}

// registerReader fills buf with consecutive registers starting at reg.
type registerReader func(reg byte, buf []byte) error

func openI2C() (registerReader, func(), error) {
	f, err := os.OpenFile(i2cDevice, os.O_RDWR, 0)
	if err != nil {
		return nil, nil, err
	}
	read := func(reg byte, buf []byte) error {
		var err error
		for attempt := range i2cReadAttempts {
			if attempt > 0 {
				time.Sleep(i2cRetryDelay)
			}
			if err = readRegisters(f, reg, buf); err == nil {
				return nil
			}
		}
		return fmt.Errorf("read register 0x%02x: %w", reg, err)
	}
	return read, func() { _ = f.Close() }, nil
}

// readRegisters writes the register number and reads the answer in one bus transaction.
func readRegisters(f *os.File, reg byte, buf []byte) error {
	register := []byte{reg}
	msgs := []i2cMsg{
		{addr: upsAddress, len: 1, buf: &register[0]},
		{addr: upsAddress, flags: i2cFlagRead, len: uint16(len(buf)), buf: &buf[0]},
	}
	data := i2cRdwr{msgs: &msgs[0], nmsgs: uint32(len(msgs))}
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, f.Fd(), ioctlI2CRdwr, uintptr(unsafe.Pointer(&data)))
	runtime.KeepAlive(msgs)
	runtime.KeepAlive(register)
	if errno != 0 {
		return errno
	}
	return nil
}
