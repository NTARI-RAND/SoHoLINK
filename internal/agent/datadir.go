package agent

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// The agent's data folder, %PROGRAMDATA%\SoHoLINK on Windows, holds the
// node's secrets: agent.conf (token_secret, spire_join_token),
// spire-agent.conf (the join token again) and the SPIRE agent's keys.
// %PROGRAMDATA% lets every local user read the files below it and create
// new files and folders, and a folder made there inherits that. So the
// installer and the agent both give the data folder its own protected
// DACL: full control for SYSTEM and Administrators, nothing else, nothing
// inherited.

// dataDirSDDL is the data folder's DACL in SDDL form. P (protected) means
// nothing is inherited from %PROGRAMDATA%. Each entry gives full control
// (FA) to SYSTEM (SY) or Administrators (BA), and files and subfolders
// inherit it (OICI). installer/windows/SoHoLINK.wxs sets the same string
// on the folder with PermissionEx; TestDataDirSDDLMatchesInstaller keeps
// the two equal.
const dataDirSDDL = "D:PAI(A;OICI;FA;;;SY)(A;OICI;FA;;;BA)"

// ErrUnsafeDataDir is wrapped by LoadConfig and SaveConfig errors when the
// data folder is a link or junction, is not a folder, or is owned by
// someone other than SYSTEM or Administrators. The agent then neither
// reads nor writes its secrets there. An administrator has to look at the
// folder, remove it, and install the agent again.
var ErrUnsafeDataDir = errors.New("unsafe agent data folder")

// The only owners the data folder may have.
const (
	sidLocalSystem    = "S-1-5-18"
	sidAdministrators = "S-1-5-32-544"
)

// Windows file attribute bits (winnt.h). They are defined here so the
// checks that use them can be tested on any platform.
const (
	fileAttributeDirectory    = 0x10
	fileAttributeReparsePoint = 0x400
)

// defaultDataDir returns %PROGRAMDATA%\SoHoLINK, or "" when PROGRAMDATA
// is not set (as on Linux and macOS).
func defaultDataDir() string {
	if dir := os.Getenv("PROGRAMDATA"); dir != "" {
		return filepath.Join(dir, "SoHoLINK")
	}
	return ""
}

// secureConfigDir prepares dir, the folder that holds agent.conf. If dir
// is the agent's data folder, lockDataDir checks and locks it (this does
// something only on Windows). Any other folder keeps its permissions: the
// agent must not change a folder that is not its own. If create is true,
// a missing folder is created.
func secureConfigDir(dir string, create bool) error {
	if dataDir := defaultDataDir(); dataDir != "" && sameDir(dir, dataDir) {
		return lockDataDir(dir, create)
	}
	if create {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return fmt.Errorf("mkdir: %w", err)
		}
	}
	return nil
}

// sameDir reports whether a and b name the same folder. Windows paths
// ignore case, so the comparison does too.
func sameDir(a, b string) bool {
	return strings.EqualFold(filepath.Clean(a), filepath.Clean(b))
}

// ownerAllowed reports whether a SID (in S-1-... form) may own the data
// folder. Only SYSTEM and Administrators may.
func ownerAllowed(sid string) bool {
	return sid == sidLocalSystem || sid == sidAdministrators
}

// checkDataDirAttributes refuses anything but a plain folder. A reparse
// point (symbolic link, junction or mount point) is refused even if it
// leads to a folder, because files written through it would land
// somewhere else.
func checkDataDirAttributes(dir string, attrs uint32) error {
	if attrs&fileAttributeReparsePoint != 0 {
		return fmt.Errorf("%w: %s is a link or junction (reparse point)", ErrUnsafeDataDir, dir)
	}
	if attrs&fileAttributeDirectory == 0 {
		return fmt.Errorf("%w: %s is not a folder", ErrUnsafeDataDir, dir)
	}
	return nil
}

// checkDataDirOwner refuses a folder whose owner okOwner rejects. Any
// other owner means someone else made the folder (any local user can,
// before the agent is installed), and an owner can always change the
// folder's permissions again.
func checkDataDirOwner(dir, ownerSID string, okOwner func(sid string) bool) error {
	if !okOwner(ownerSID) {
		return fmt.Errorf("%w: %s is owned by %s, not SYSTEM or Administrators", ErrUnsafeDataDir, dir, ownerSID)
	}
	return nil
}

// writeNewFile writes data to path in a file that it creates. Anything
// already at path is removed first, so the data never goes into a file,
// or through a link, that someone else left there, and the new file gets
// the folder's permissions (and perm on Unix).
func writeNewFile(path string, data []byte, perm os.FileMode) error {
	if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, perm)
	if err != nil {
		return err
	}
	if _, err := f.Write(data); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}
