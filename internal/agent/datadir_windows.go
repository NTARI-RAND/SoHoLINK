//go:build windows

package agent

import (
	"errors"
	"fmt"
	"io/fs"
	"unsafe"

	"golang.org/x/sys/windows"
)

// lockDataDir checks the agent's data folder and gives it the protected
// DACL dataDirSDDL. See lockDir.
func lockDataDir(dir string, create bool) error {
	return lockDir(dir, create, ownerAllowed)
}

// lockDir checks dir and gives it the protected DACL dataDirSDDL.
//
// If create is true and dir is missing, dir is created with that DACL and
// with Administrators as owner, so it is never open, not even for a
// moment. If create is false and dir is missing, there is nothing to lock
// yet, and lockDir returns nil.
//
// The folder is opened once, without following links, and every check and
// change goes through that handle, so it cannot be swapped for another
// folder in between. While the handle is open the folder cannot be renamed
// or deleted (no FILE_SHARE_DELETE). lockDir refuses the folder, with an
// error wrapping ErrUnsafeDataDir, if it is a reparse point or not a
// folder, or if okOwner rejects its owner. Setting the DACL also passes its
// inheritable entries down to the files and folders already inside,
// replacing what they inherited from %PROGRAMDATA%.
func lockDir(dir string, create bool, okOwner func(sid string) bool) error {
	sd, err := windows.SecurityDescriptorFromString(dataDirSDDL)
	if err != nil {
		return fmt.Errorf("data folder: parse SDDL: %w", err)
	}
	dacl, _, err := sd.DACL()
	if err != nil {
		return fmt.Errorf("data folder: read DACL: %w", err)
	}
	name, err := windows.UTF16PtrFromString(dir)
	if err != nil {
		return fmt.Errorf("data folder: %w", err)
	}

	if create {
		// The owner must be a SID in the caller's token: Administrators is
		// one for SYSTEM and for an elevated administrator.
		csd, err := windows.SecurityDescriptorFromString("O:BA" + dataDirSDDL)
		if err != nil {
			return fmt.Errorf("data folder: parse SDDL: %w", err)
		}
		sa := windows.SecurityAttributes{SecurityDescriptor: csd}
		sa.Length = uint32(unsafe.Sizeof(sa))
		if err := windows.CreateDirectory(name, &sa); err != nil && !errors.Is(err, windows.ERROR_ALREADY_EXISTS) {
			return fmt.Errorf("data folder: create %s: %w", dir, err)
		}
	}

	// FILE_LIST_DIRECTORY and FILE_TRAVERSE let SetSecurityInfo reach the
	// files inside. Not MAXIMUM_ALLOWED: with it SetSecurityInfo does not
	// pass the new entries down.
	h, err := windows.CreateFile(name,
		windows.READ_CONTROL|windows.WRITE_DAC|windows.FILE_READ_ATTRIBUTES|
			windows.FILE_LIST_DIRECTORY|windows.FILE_TRAVERSE,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE,
		nil, windows.OPEN_EXISTING,
		windows.FILE_FLAG_BACKUP_SEMANTICS|windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if err != nil {
		if !create && errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		return fmt.Errorf("data folder: open %s: %w", dir, err)
	}
	defer windows.CloseHandle(h) //nolint:errcheck

	if err := checkHandleAttributes(h, dir); err != nil {
		return err
	}
	osd, err := windows.GetSecurityInfo(h, windows.SE_FILE_OBJECT, windows.OWNER_SECURITY_INFORMATION)
	if err != nil {
		return fmt.Errorf("data folder: read owner of %s: %w", dir, err)
	}
	owner, _, err := osd.Owner()
	if err != nil {
		return fmt.Errorf("data folder: read owner of %s: %w", dir, err)
	}
	ownerSID := "(none)"
	if owner != nil {
		ownerSID = owner.String()
	}
	if err := checkDataDirOwner(dir, ownerSID, okOwner); err != nil {
		return err
	}

	if err := windows.SetSecurityInfo(h, windows.SE_FILE_OBJECT,
		windows.DACL_SECURITY_INFORMATION|windows.PROTECTED_DACL_SECURITY_INFORMATION,
		nil, nil, dacl, nil); err != nil {
		return fmt.Errorf("data folder: set permissions on %s: %w", dir, err)
	}

	// Check again, in case the folder was made a link before the new DACL
	// took effect.
	return checkHandleAttributes(h, dir)
}

// checkHandleAttributes reads the attributes of the open folder h and
// refuses anything but a plain folder.
func checkHandleAttributes(h windows.Handle, dir string) error {
	var info windows.ByHandleFileInformation
	if err := windows.GetFileInformationByHandle(h, &info); err != nil {
		return fmt.Errorf("data folder: read attributes of %s: %w", dir, err)
	}
	return checkDataDirAttributes(dir, info.FileAttributes)
}
