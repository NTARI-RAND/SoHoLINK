package agent

import (
	"encoding/xml"
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

// TestDataDirSDDLMatchesInstaller checks that the MSI gives the data folder
// the same DACL as the agent: exactly one PermissionEx in SoHoLINK.wxs, in
// the WiX core namespace, inside the DataDir component's CreateFolder, with
// Sddl equal to dataDirSDDL.
func TestDataDirSDDLMatchesInstaller(t *testing.T) {
	const wixNS = "http://wixtoolset.org/schemas/v4/wxs"

	f, err := os.Open(filepath.Join("..", "..", "installer", "windows", "SoHoLINK.wxs"))
	if err != nil {
		t.Fatalf("open installer source: %v", err)
	}
	defer f.Close()

	type found struct{ sddl, parent, component, space string }
	var perms []found
	var stack []xml.StartElement
	component := ""

	dec := xml.NewDecoder(f)
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatalf("parse installer source: %v", err)
		}
		switch el := tok.(type) {
		case xml.StartElement:
			if el.Name.Local == "Component" {
				for _, a := range el.Attr {
					if a.Name.Local == "Id" {
						component = a.Value
					}
				}
			}
			if el.Name.Local == "PermissionEx" {
				p := found{component: component, space: el.Name.Space}
				if len(stack) > 0 {
					p.parent = stack[len(stack)-1].Name.Local
				}
				for _, a := range el.Attr {
					if a.Name.Local == "Sddl" {
						p.sddl = a.Value
					}
				}
				perms = append(perms, p)
			}
			stack = append(stack, el)
		case xml.EndElement:
			stack = stack[:len(stack)-1]
			if el.Name.Local == "Component" {
				component = ""
			}
		}
	}

	if len(perms) != 1 {
		t.Fatalf("found %d PermissionEx elements in SoHoLINK.wxs, want 1: %+v", len(perms), perms)
	}
	p := perms[0]
	if p.space != wixNS {
		t.Errorf("PermissionEx namespace = %q, want the WiX core namespace %q", p.space, wixNS)
	}
	if p.parent != "CreateFolder" || p.component != "DataDir" {
		t.Errorf("PermissionEx is in %s of component %q, want CreateFolder of component \"DataDir\"", p.parent, p.component)
	}
	if p.sddl != dataDirSDDL {
		t.Errorf("installer Sddl = %q, agent dataDirSDDL = %q; they must be equal", p.sddl, dataDirSDDL)
	}
}

// TestDataDirSDDLGrantsOnlySystemAndAdministrators reads dataDirSDDL entry
// by entry: a protected DACL, and only allow entries for full control that
// files and subfolders inherit, for SYSTEM and Administrators.
func TestDataDirSDDLGrantsOnlySystemAndAdministrators(t *testing.T) {
	rest, ok := strings.CutPrefix(dataDirSDDL, "D:")
	if !ok {
		t.Fatalf("dataDirSDDL %q does not start with D:", dataDirSDDL)
	}
	flags, aces, ok := strings.Cut(rest, "(")
	if !ok {
		t.Fatalf("dataDirSDDL %q has no entries", dataDirSDDL)
	}
	if !strings.Contains(flags, "P") {
		t.Errorf("DACL flags %q lack P: the folder would inherit from %%PROGRAMDATA%%", flags)
	}
	var trustees []string
	for _, ace := range strings.Split(strings.TrimSuffix(aces, ")"), ")(") {
		// type;flags;rights;object guid;inherit object guid;trustee
		parts := strings.Split(ace, ";")
		if len(parts) != 6 {
			t.Fatalf("entry %q has %d fields, want 6", ace, len(parts))
		}
		if parts[0] != "A" || parts[1] != "OICI" || parts[2] != "FA" || parts[3] != "" || parts[4] != "" {
			t.Errorf("entry %q: want A;OICI;FA;;;<trustee>", ace)
		}
		trustees = append(trustees, parts[5])
	}
	if want := []string{"SY", "BA"}; !slices.Equal(trustees, want) {
		t.Errorf("trustees = %v, want %v", trustees, want)
	}
}

func TestOwnerAllowed(t *testing.T) {
	cases := []struct {
		sid  string
		want bool
	}{
		{"S-1-5-18", true},     // SYSTEM
		{"S-1-5-32-544", true}, // Administrators
		{"S-1-5-32-545", false},
		{"S-1-1-0", false},
		{"S-1-3-0", false},
		{"S-1-5-11", false},
		{"S-1-5-80-956008885-3418522649-1831038044-1853292631-2271478464", false}, // TrustedInstaller
		{"S-1-5-21-1004336348-1177238915-682003330-1001", false},
		{"(none)", false},
		{"", false},
	}
	for _, c := range cases {
		if got := ownerAllowed(c.sid); got != c.want {
			t.Errorf("ownerAllowed(%q) = %v, want %v", c.sid, got, c.want)
		}
	}
}

func TestCheckDataDirOwner(t *testing.T) {
	if err := checkDataDirOwner("d", sidLocalSystem, ownerAllowed); err != nil {
		t.Errorf("SYSTEM owner refused: %v", err)
	}
	if err := checkDataDirOwner("d", sidAdministrators, ownerAllowed); err != nil {
		t.Errorf("Administrators owner refused: %v", err)
	}
	err := checkDataDirOwner("d", "S-1-5-21-1-2-3-1001", ownerAllowed)
	if !errors.Is(err, ErrUnsafeDataDir) {
		t.Fatalf("user owner: err = %v, want ErrUnsafeDataDir", err)
	}
	if !strings.Contains(err.Error(), "S-1-5-21-1-2-3-1001") {
		t.Errorf("error %q does not name the owner", err)
	}
}

func TestCheckDataDirAttributes(t *testing.T) {
	cases := []struct {
		name  string
		attrs uint32
		ok    bool
	}{
		{"plain folder", fileAttributeDirectory, true},
		{"hidden system folder", fileAttributeDirectory | 0x2 | 0x4, true},
		{"junction or folder link", fileAttributeDirectory | fileAttributeReparsePoint, false},
		{"file link", fileAttributeReparsePoint, false},
		{"file", 0x20, false},
	}
	for _, c := range cases {
		err := checkDataDirAttributes("d", c.attrs)
		if c.ok && err != nil {
			t.Errorf("%s: refused: %v", c.name, err)
		}
		if !c.ok && !errors.Is(err, ErrUnsafeDataDir) {
			t.Errorf("%s: err = %v, want ErrUnsafeDataDir", c.name, err)
		}
	}
}

func TestSameDir(t *testing.T) {
	base := filepath.Join(string(filepath.Separator)+"data", "SoHoLINK")
	cases := []struct {
		a, b string
		want bool
	}{
		{base, base, true},
		{base, base + string(filepath.Separator), true},
		{base, strings.ToLower(base), true},
		{base, filepath.Join(base, ".."), false},
		{base, base + "2", false},
		{base, filepath.Join(base, "spire"), false},
		{"agent.conf", base, false},
	}
	for _, c := range cases {
		if got := sameDir(c.a, c.b); got != c.want {
			t.Errorf("sameDir(%q, %q) = %v, want %v", c.a, c.b, got, c.want)
		}
	}
}

func TestDefaultConfigPathUsesDataDir(t *testing.T) {
	pd := t.TempDir()
	t.Setenv("PROGRAMDATA", pd)
	want := filepath.Join(pd, "SoHoLINK", "agent.conf")
	if got := DefaultConfigPath(); got != want {
		t.Errorf("DefaultConfigPath() = %q, want %q", got, want)
	}
	if got := defaultDataDir(); !sameDir(got, filepath.Dir(DefaultConfigPath())) {
		t.Errorf("defaultDataDir() = %q is not the folder of DefaultConfigPath()", got)
	}

	t.Setenv("PROGRAMDATA", "")
	if got := DefaultConfigPath(); got != "agent.conf" {
		t.Errorf("without PROGRAMDATA, DefaultConfigPath() = %q, want agent.conf", got)
	}
}

func TestSaveLoadConfigRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a", "b", "agent.conf")
	want := NodeConfig{NodeID: "node-1", TokenSecret: "abcd", SpireJoinToken: "join"}
	if err := SaveConfig(path, want); err != nil {
		t.Fatalf("SaveConfig: %v", err)
	}
	got, err := LoadConfig(path)
	if err != nil {
		t.Fatalf("LoadConfig: %v", err)
	}
	if got != want {
		t.Errorf("LoadConfig = %+v, want %+v", got, want)
	}
	if runtime.GOOS != "windows" {
		fi, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if perm := fi.Mode().Perm(); perm != 0o600 {
			t.Errorf("agent.conf mode = %o, want 600", perm)
		}
	}
}

func TestLoadConfigMissingFile(t *testing.T) {
	_, err := LoadConfig(filepath.Join(t.TempDir(), "agent.conf"))
	if !errors.Is(err, os.ErrNotExist) {
		t.Errorf("err = %v, want one wrapping os.ErrNotExist", err)
	}
}

// TestSaveConfigReplacesExistingFile: a file left at the path (here with
// loose permissions) is replaced by a new file, not written into.
func TestSaveConfigReplacesExistingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "agent.conf")
	if err := os.WriteFile(path, []byte("not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	want := NodeConfig{NodeID: "node-1", TokenSecret: "abcd"}
	if err := SaveConfig(path, want); err != nil {
		t.Fatalf("SaveConfig: %v", err)
	}
	got, err := LoadConfig(path)
	if err != nil || got != want {
		t.Fatalf("LoadConfig = %+v, %v; want %+v", got, err, want)
	}
	if runtime.GOOS != "windows" {
		fi, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if perm := fi.Mode().Perm(); perm != 0o600 {
			t.Errorf("agent.conf mode = %o, want 600", perm)
		}
	}
}

// TestSaveConfigDoesNotWriteThroughLink: a link left at the path is
// replaced; the file it points to is not touched.
func TestSaveConfigDoesNotWriteThroughLink(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "elsewhere")
	if err := os.WriteFile(target, []byte("untouched"), 0o644); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "agent.conf")
	if err := os.Symlink(target, path); err != nil {
		t.Skipf("cannot make a symbolic link here: %v", err)
	}
	if err := SaveConfig(path, NodeConfig{NodeID: "node-1", TokenSecret: "abcd"}); err != nil {
		t.Fatalf("SaveConfig: %v", err)
	}
	if b, err := os.ReadFile(target); err != nil || string(b) != "untouched" {
		t.Errorf("link target = %q, %v; want it untouched", b, err)
	}
	fi, err := os.Lstat(path)
	if err != nil {
		t.Fatal(err)
	}
	if !fi.Mode().IsRegular() {
		t.Errorf("agent.conf mode = %v, want a regular file", fi.Mode())
	}
}
