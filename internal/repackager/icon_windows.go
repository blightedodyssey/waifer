package repackager

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	resourceDLL         = windows.NewLazySystemDLL("kernel32.dll")
	beginResourceUpdate = resourceDLL.NewProc("BeginUpdateResourceW")
	writeResource       = resourceDLL.NewProc("UpdateResourceW")
	endResourceUpdate   = resourceDLL.NewProc("EndUpdateResourceW")
)

const (
	rtIcon      = 3
	rtGroupIcon = 14
	icoEntryLen = 16
)

func setLauncherIcon(exe, iconPath string) error {
	icon, err := os.Open(iconPath)
	if err != nil {
		return err
	}
	defer icon.Close()
	const maxIconBytes = 16 << 20
	data, err := io.ReadAll(io.LimitReader(icon, maxIconBytes+1))
	if err != nil {
		return err
	}
	if len(data) < 6 || len(data) > maxIconBytes || binary.LittleEndian.Uint32(data[:4]) != 0x00010000 {
		return errors.New("the chosen file is not a valid Windows icon")
	}
	count := int(binary.LittleEndian.Uint16(data[4:6]))
	if count == 0 || count > 64 || len(data) < 6+count*icoEntryLen {
		return errors.New("the icon image directory is invalid")
	}
	exeName, err := windows.UTF16PtrFromString(exe)
	if err != nil {
		return err
	}
	handle, _, callErr := beginResourceUpdate.Call(uintptr(unsafe.Pointer(exeName)), 0)
	if handle == 0 {
		return fmt.Errorf("open Windows resources: %w", callErr)
	}
	discard := true
	defer func() {
		if discard {
			endResourceUpdate.Call(handle, 1)
		}
	}()
	group := append([]byte{}, data[:6]...)
	for n := range count {
		start := 6 + n*icoEntryLen
		entry := data[start : start+icoEntryLen]
		size := uint64(binary.LittleEndian.Uint32(entry[8:12]))
		offset := uint64(binary.LittleEndian.Uint32(entry[12:16]))
		if size == 0 || offset < uint64(6+count*icoEntryLen) || offset+size > uint64(len(data)) {
			return errors.New("the icon contains an invalid image range")
		}
		id := uint16(n + 1)
		if err := updateIconResource(handle, rtIcon, id, data[offset:offset+size]); err != nil {
			return err
		}
		group = binary.LittleEndian.AppendUint16(append(group, entry[:12]...), id)
	}
	if err := updateIconResource(handle, rtGroupIcon, 1, group); err != nil {
		return err
	}
	discard = false
	if ok, _, callErr := endResourceUpdate.Call(handle, 0); ok == 0 {
		return fmt.Errorf("save Windows icon resources: %w", callErr)
	}
	return nil
}

func updateIconResource(handle, typ uintptr, id uint16, data []byte) error {
	// Integer resource identifiers and language-neutral resources.
	ok, _, callErr := writeResource.Call(handle, typ, uintptr(id), 0, uintptr(unsafe.Pointer(&data[0])), uintptr(len(data)))
	if ok == 0 {
		return fmt.Errorf("write Windows icon resource: %w", callErr)
	}
	return nil
}
