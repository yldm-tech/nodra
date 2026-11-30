package nodra_test

import (
	"debug/elf"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// staticLinuxEnv is the environment of a CGO_ENABLED=0 Linux build, in which MyGo's purego fallback would make the executable dynamically linked against glibc.
func staticLinuxEnv() []string {
	return append(os.Environ(), "CGO_ENABLED=0", "GOOS=linux", "GOARCH=amd64", "GOFLAGS=", "GOWORK=off")
}

// TestRootPackageDoesNotLinkMyGo checks that a program that uses only the root package and DevTools does not link MyGo or purego, so its CGO_ENABLED=0 Linux build is a static executable that runs in scratch, distroless-static and musl images. The helpers that take a *mygo.Window are in nativeui for this reason.
func TestRootPackageDoesNotLinkMyGo(t *testing.T) {
	if testing.Short() {
		t.Skip("invokes the go command")
	}
	goCmd, err := exec.LookPath("go")
	if err != nil {
		t.Skip("go command not found")
	}
	env := staticLinuxEnv()

	list := exec.Command(goCmd, "list", "-deps", ".", "./devtools", "./examples/basic")
	list.Env = env
	out, err := list.CombinedOutput()
	if err != nil {
		t.Fatalf("go list: %v\n%s", err, out)
	}
	for _, pkg := range strings.Fields(string(out)) {
		if strings.HasPrefix(pkg, "github.com/egoist/") || strings.HasPrefix(pkg, "github.com/ebitengine/") {
			t.Errorf("the root package, devtools or examples/basic depends on %s", pkg)
		}
	}

	binary := filepath.Join(t.TempDir(), "basic")
	build := exec.Command(goCmd, "build", "-o", binary, "./examples/basic")
	build.Env = env
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}
	file, err := elf.Open(binary)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = file.Close() }()
	for _, prog := range file.Progs {
		if prog.Type == elf.PT_INTERP {
			t.Fatal("the CGO_ENABLED=0 linux build of examples/basic has a PT_INTERP header; it is dynamically linked")
		}
	}
}

// TestIntegrationsLinkMyGo pins what docs/support.md, docs/architecture.md and the READMEs say about the integrations: bridge and nativeui import MyGo, so a program that uses either links it. If that changes, update those documents together.
func TestIntegrationsLinkMyGo(t *testing.T) {
	if testing.Short() {
		t.Skip("invokes the go command")
	}
	goCmd, err := exec.LookPath("go")
	if err != nil {
		t.Skip("go command not found")
	}
	for _, pkg := range []string{"./bridge", "./nativeui"} {
		list := exec.Command(goCmd, "list", "-deps", pkg)
		list.Env = staticLinuxEnv()
		out, err := list.CombinedOutput()
		if err != nil {
			t.Fatalf("go list %s: %v\n%s", pkg, err, out)
		}
		if !strings.Contains("\n"+string(out), "\ngithub.com/egoist/mygo\n") {
			t.Errorf("%s no longer links github.com/egoist/mygo; update the docs that say it does", pkg)
		}
	}
}
