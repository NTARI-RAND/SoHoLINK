//go:build windows

package agent

import (
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"golang.org/x/sys/windows"
)

func currentUserSID(t *testing.T) string {
	t.Helper()
	tu, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		t.Fatalf("read current user: %v", err)
	}
	return tu.User.Sid.String()
}

func ownerOf(t *testing.T, path string) string {
	t.Helper()
	sd, err := windows.GetNamedSecurityInfo(path, windows.SE_FILE_OBJECT, windows.OWNER_SECURITY_INFORMATION)
	if err != nil {
		t.Fatalf("read owner of %s: %v", path, err)
	}
	owner, _, err := sd.Owner()
	if err != nil || owner == nil {
		t.Fatalf("read owner of %s: %v", path, err)
	}
	return owner.String()
}

// daclOf returns the DACL of path in SDDL form.
func daclOf(t *testing.T, path string) string {
	t.Helper()
	sd, err := windows.GetNamedSecurityInfo(path, windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION)
	if err != nil {
		t.Fatalf("read DACL of %s: %v", path, err)
	}
	return sd.String()
}

// aceTrustees returns the trustee of each entry in an SDDL DACL, and
// whether every entry is inherited (ID).
func aceTrustees(sddl string) (trustees []string, allInherited bool) {
	allInherited = true
	_, aces, _ := strings.Cut(sddl, "(")
	for _, ace := range strings.Split(strings.TrimSuffix(aces, ")"), ")(") {
		parts := strings.Split(ace, ";")
		trustees = append(trustees, parts[len(parts)-1])
		if !strings.Contains(parts[1], "ID") {
			allInherited = false
		}
	}
	return trustees, allInherited
}

// giveBack gives the current user full control of dir again at the end of
// the test, so that t.TempDir can delete it. The user owns dir, so it may
// change the DACL even when the DACL grants it nothing.
func giveBack(t *testing.T, dir, sid string) {
	t.Cleanup(func() {
		sd, err := windows.SecurityDescriptorFromString("D:(A;OICI;FA;;;" + sid + ")")
		if err != nil {
			t.Errorf("cleanup: %v", err)
			return
		}
		dacl, _, err := sd.DACL()
		if err != nil {
			t.Errorf("cleanup: %v", err)
			return
		}
		if err := windows.SetNamedSecurityInfo(dir, windows.SE_FILE_OBJECT,
			windows.DACL_SECURITY_INFORMATION|windows.UNPROTECTED_DACL_SECURITY_INFORMATION,
			nil, nil, dacl, nil); err != nil {
			t.Errorf("cleanup: give %s back: %v", dir, err)
		}
	})
}

// TestLockDirSetsProtectedDACL locks a folder that already holds a file and
// a subfolder. The folder gets exactly dataDirSDDL, and the file and
// subfolder lose what they inherited before (here, the current user's
// entry) and inherit only SYSTEM and Administrators.
func TestLockDirSetsProtectedDACL(t *testing.T) {
	me := currentUserSID(t)
	dir := t.TempDir()
	file := filepath.Join(dir, "agent.conf")
	if err := os.WriteFile(file, []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	sub := filepath.Join(dir, "spire")
	if err := os.Mkdir(sub, 0o700); err != nil {
		t.Fatal(err)
	}
	giveBack(t, dir, me)

	// The test cannot make a folder owned by SYSTEM or Administrators
	// without elevation, so it accepts the current user as owner.
	if err := lockDir(dir, false, func(sid string) bool { return sid == me }); err != nil {
		t.Fatalf("lockDir: %v", err)
	}

	if got := daclOf(t, dir); got != dataDirSDDL {
		t.Errorf("folder DACL = %q, want %q", got, dataDirSDDL)
	}
	for _, p := range []string{file, sub} {
		got := daclOf(t, p)
		trustees, inherited := aceTrustees(got)
		if !slices.Equal(trustees, []string{"SY", "BA"}) || !inherited {
			t.Errorf("%s DACL = %q, want only entries inherited from the folder, for SY and BA", filepath.Base(p), got)
		}
	}
}

// TestLockDataDirRefusesUserOwnedFolder: a folder owned by an ordinary
// user is refused and keeps its DACL.
func TestLockDataDirRefusesUserOwnedFolder(t *testing.T) {
	dir := t.TempDir()
	if owner := ownerOf(t, dir); ownerAllowed(owner) {
		t.Skipf("the temp folder is owned by %s here", owner)
	}
	before := daclOf(t, dir)
	err := lockDataDir(dir, false)
	if !errors.Is(err, ErrUnsafeDataDir) {
		t.Fatalf("err = %v, want ErrUnsafeDataDir", err)
	}
	if after := daclOf(t, dir); after != before {
		t.Errorf("DACL changed from %q to %q", before, after)
	}
}

// TestLockDirRefusesJunction: a junction is refused, whoever owns it, and
// the folder it leads to is not changed.
func TestLockDirRefusesJunction(t *testing.T) {
	base := t.TempDir()
	target := filepath.Join(base, "target")
	if err := os.Mkdir(target, 0o700); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(base, "link")
	if out, err := exec.Command("cmd", "/c", "mklink", "/J", link, target).CombinedOutput(); err != nil {
		t.Skipf("cannot make a junction: %v: %s", err, out)
	}
	before := daclOf(t, target)
	anyOwner := func(string) bool { return true }

	for _, create := range []bool{false, true} {
		err := lockDir(link, create, anyOwner)
		if !errors.Is(err, ErrUnsafeDataDir) || !strings.Contains(err.Error(), "reparse point") {
			t.Errorf("create=%v: err = %v, want ErrUnsafeDataDir for a reparse point", create, err)
		}
	}
	if after := daclOf(t, target); after != before {
		t.Errorf("junction target DACL changed from %q to %q", before, after)
	}
}

// TestLockDataDirMissingFolder: loading (create=false) leaves a missing
// folder missing; there is nothing to lock yet.
func TestLockDataDirMissingFolder(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "SoHoLINK")
	if err := lockDataDir(dir, false); err != nil {
		t.Fatalf("lockDataDir: %v", err)
	}
	if _, err := os.Lstat(dir); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("folder exists after lockDataDir(create=false): %v", err)
	}
}

// TestLockDataDirCreate: saving (create=true) makes the folder locked from
// the start, owned by Administrators. Without elevation, Administrators
// cannot be the owner, so creation fails and nothing is made.
func TestLockDataDirCreate(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "SoHoLINK")
	err := lockDataDir(dir, true)

	if !windows.GetCurrentProcessToken().IsElevated() {
		if err == nil {
			giveBack(t, dir, currentUserSID(t))
			t.Fatal("lockDataDir(create=true) succeeded without elevation")
		}
		if _, statErr := os.Lstat(dir); !errors.Is(statErr, fs.ErrNotExist) {
			t.Errorf("folder exists after a failed create: %v", statErr)
		}
		return
	}

	if err != nil {
		t.Fatalf("lockDataDir: %v", err)
	}
	if owner := ownerOf(t, dir); owner != sidAdministrators {
		t.Errorf("owner = %s, want Administrators (%s)", owner, sidAdministrators)
	}
	if got := daclOf(t, dir); got != dataDirSDDL {
		t.Errorf("folder DACL = %q, want %q", got, dataDirSDDL)
	}
}
