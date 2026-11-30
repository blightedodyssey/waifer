package repackager

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"

	"github.com/go-ole/go-ole"
	"github.com/go-ole/go-ole/oleutil"
	"golang.org/x/sys/windows"
)

func Launch(path string) error {
	cmd := exec.Command(path)
	cmd.Dir = filepath.Dir(path)
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: windows.CREATE_NO_WINDOW}
	if err := cmd.Start(); err != nil {
		return err
	}
	go cmd.Wait()
	return nil
}

func shortcutPath(app App) (string, error) {
	desktop, err := windows.KnownFolderPath(windows.FOLDERID_Desktop, windows.KF_FLAG_DEFAULT)
	if err != nil {
		return "", err
	}
	return filepath.Join(desktop, "Waifer - "+app.Name+".lnk"), nil
}

func createShortcut(app App) error {
	path, err := shortcutPath(app)
	if err != nil {
		return err
	}
	if _, err := os.Lstat(path); err == nil {
		return errors.New("a Desktop shortcut with that name already exists")
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return withShortcut(path, func(link *ole.IDispatch) error {
		if err := setShortcutProperty(link, "TargetPath", app.ExePath); err != nil {
			return err
		}
		if err := setShortcutProperty(link, "WorkingDirectory", filepath.Dir(app.ExePath)); err != nil {
			return err
		}
		if err := setShortcutProperty(link, "IconLocation", app.ExePath+",0"); err != nil {
			return err
		}
		value, err := oleutil.CallMethod(link, "Save")
		if value != nil {
			value.Clear()
		}
		return err
	})
}

func removeShortcut(app App) error {
	path, err := shortcutPath(app)
	if err != nil {
		return err
	}
	if _, err := os.Lstat(path); errors.Is(err, os.ErrNotExist) {
		return nil
	} else if err != nil {
		return err
	}
	return withShortcut(path, func(link *ole.IDispatch) error {
		value, err := oleutil.GetProperty(link, "TargetPath")
		if err != nil {
			return err
		}
		defer value.Clear()
		if strings.EqualFold(filepath.Clean(value.ToString()), filepath.Clean(app.ExePath)) {
			return os.Remove(path)
		}
		return nil
	})
}

func setShortcutProperty(link *ole.IDispatch, name, value string) error {
	result, err := oleutil.PutProperty(link, name, value)
	if result != nil {
		result.Clear()
	}
	return err
}

func withShortcut(path string, use func(*ole.IDispatch) error) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if err := ole.CoInitializeEx(0, ole.COINIT_APARTMENTTHREADED); err != nil {
		var oleError *ole.OleError
		if !errors.As(err, &oleError) || oleError.Code() != 1 { // S_FALSE: already initialized in this apartment.
			return err
		}
	}
	defer ole.CoUninitialize()
	object, err := oleutil.CreateObject("WScript.Shell")
	if err != nil {
		return err
	}
	defer object.Release()
	shell, err := object.QueryInterface(ole.IID_IDispatch)
	if err != nil {
		return err
	}
	defer shell.Release()
	result, err := oleutil.CallMethod(shell, "CreateShortcut", path)
	if err != nil {
		return err
	}
	defer result.Clear()
	return use(result.ToIDispatch())
}
