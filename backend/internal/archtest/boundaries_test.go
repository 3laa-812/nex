package archtest

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const root = "github.com/3laa-812/nex/backend/internal/"

// moduleOf returns the module name for a package under internal/modules, or "".
func moduleOf(path string) string {
	rest, ok := strings.CutPrefix(path, root+"modules/")
	if !ok {
		return ""
	}
	name, _, _ := strings.Cut(rest, "/")
	return name
}

type listedPkg struct {
	ImportPath   string
	Imports      []string
	TestImports  []string
	XTestImports []string
	Error        *struct{ Err string }
}

func TestModuleBoundaries(t *testing.T) {
	dir := moduleRoot(t)
	cmd := exec.CommandContext(t.Context(), "go", "list", "-json", "./internal/...")
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			t.Fatalf("go list: %v\n%s", err, exitErr.Stderr)
		}
		t.Fatalf("go list: %v", err)
	}

	dec := json.NewDecoder(bytes.NewReader(out))
	for dec.More() {
		var p listedPkg
		if err := dec.Decode(&p); err != nil {
			t.Fatalf("decode go list: %v", err)
		}
		if p.Error != nil {
			t.Errorf("%s: %s", p.ImportPath, p.Error.Err)
			continue
		}
		checkPkg(t, p.ImportPath, p.Imports)
		checkPkg(t, p.ImportPath, p.TestImports)
		checkPkg(t, p.ImportPath, p.XTestImports)
	}
}

func checkPkg(t *testing.T, pkgPath string, imports []string) {
	t.Helper()
	from := moduleOf(pkgPath)
	for _, imp := range imports {
		to := moduleOf(imp)
		if to == "" || from == to {
			continue
		}
		switch {
		case strings.HasPrefix(pkgPath, root+"platform"):
			t.Errorf("%s imports module %s: platform must not depend on modules", pkgPath, to)
		case strings.HasPrefix(pkgPath, root+"composition"):
			if !strings.HasSuffix(imp, "/"+to+"/app") {
				t.Errorf("%s imports %s: composition may import only app ports", pkgPath, imp)
			}
		case from != "":
			if !strings.HasSuffix(imp, "/"+to+"/app") {
				t.Errorf("%s imports %s: modules may import only another module's app port", pkgPath, imp)
			}
		}
	}
}

func TestModuleOf(t *testing.T) {
	cases := []struct {
		path string
		want string
	}{
		{"github.com/3laa-812/nex/backend/internal/platform/db", ""},
		{"github.com/3laa-812/nex/backend/internal/modules/learning/domain", "learning"},
		{"github.com/3laa-812/nex/backend/internal/modules/learning/app", "learning"},
		{"github.com/google/uuid", ""},
	}
	for _, tc := range cases {
		if got := moduleOf(tc.path); got != tc.want {
			t.Errorf("moduleOf(%s) = %q, want %q", tc.path, got, tc.want)
		}
	}
}

func moduleRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("go.mod not found")
		}
		dir = parent
	}
}
