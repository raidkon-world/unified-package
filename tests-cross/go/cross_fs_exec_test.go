package cross_test

import (
	osexec "os/exec"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"zetep/module-data-bridge/ext/raidkon-unified/sdk/go/src/exec"
	"zetep/module-data-bridge/ext/raidkon-unified/sdk/go/src/fs"
	"zetep/module-data-bridge/ext/raidkon-unified/sdk/go/src/fs/ufsr"
)

func TestUFSRMountAndReadViaDispatch(t *testing.T) {
	if _, err := osexec.LookPath("php"); err != nil {
		t.Skip("php not installed")
	}
	dir := t.TempDir()
	img := filepath.Join(dir, "app.ufsr")
	buildUFSRImage(t, img, map[string]string{"echo.txt": "pipes-ok"})

	mount := "/app"
	u, err := ufsr.FromFile(img, mount, false)
	if err != nil {
		t.Fatal(err)
	}
	fs.AliasRegistryDefault().Register(mount, []string{"vfs:///app.bundle"}, true)
	fs.FsRegistryDefault().Register("vfs:///app.bundle", u)

	got := fs.NewEntity(mount + "/echo.txt").GetContent(nil)
	if got == nil || *got != "pipes-ok" {
		t.Fatalf("mounted read mismatch: %v", got)
	}
}

func TestExecPipesScenario(t *testing.T) {
	resp := exec.Run(exec.ExecuteSpec{Argv: []string{"echo", "pipe-test"}}, &exec.Option{
		Mode:          exec.ExecuteModeDirect,
		CaptureStdout: true,
		Wait:          true,
	})
	if resp.GetExitCode() != 0 || strings.TrimSpace(resp.GetStdout()) != "pipe-test" {
		t.Fatalf("exec pipe scenario failed: %+v", resp)
	}
}

func buildUFSRImage(t *testing.T, dest string, files map[string]string) {
	t.Helper()
	bootstrap := filepath.Clean(filepath.Join("..", "..", "..", "php", "tests", "ufsr", "bootstrap.php"))
	if _, err := os.Stat(bootstrap); err != nil {
		bootstrap = "/var/www/zetep/zetep-workspace/server/module-data-bridge/ext/raidkon-unified/sdk/php/tests/ufsr/bootstrap.php"
	}
	script := filepath.Join(filepath.Dir(dest), "pack.php")
	var b strings.Builder
	b.WriteString("<?php require ")
	b.WriteString(strconv.Quote(bootstrap))
	b.WriteString(";\nuse raidkon\\unified\\fs\\RegistryFiles; use raidkon\\unified\\fs\\provider\\ufsr\\UfsrFs;\n")
	b.WriteString("$fs = UfsrFs::fromFile(")
	b.WriteString(strconv.Quote(dest))
	b.WriteString(", allowWrite: true); $r = new RegistryFiles(); $r->addDir('',0,0,0755);\n")
	for path, content := range files {
		b.WriteString("$r->addFile(")
		b.WriteString(strconv.Quote(path))
		b.WriteString(",0,0,0644,")
		b.WriteString(strconv.Itoa(len(content)))
		b.WriteString(");\n")
	}
	b.WriteString("$fs->initRegistryFiles($r);\n")
	for path, content := range files {
		b.WriteString("$fs->putContent($fs->getRootDir().'/")
		b.WriteString(path)
		b.WriteString("', ")
		b.WriteString(strconv.Quote(content))
		b.WriteString(");\n")
	}
	if err := os.WriteFile(script, []byte(b.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	defer os.Remove(script)
	out, err := osexec.Command("php", script).CombinedOutput()
	if err != nil {
		t.Fatalf("php pack: %v\n%s", err, out)
	}
}
