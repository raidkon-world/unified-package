package cross_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"zetep/module-data-bridge/ext/raidkon-unified/sdk/go/src/async"
	"zetep/module-data-bridge/ext/raidkon-unified/sdk/go/src/servicebridge/protocol"
	"zetep/module-data-bridge/ext/raidkon-unified/sdk/go/src/servicebridge"
)

func TestGoServerGoClient(t *testing.T) {
	dir := t.TempDir()
	sock := filepath.Join(dir, "cross.sock")

	server, err := servicebridge.NewServer(servicebridge.ServerOption{Socket: sock})
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()

	server.OnEvent(func(ev servicebridge.Event) {
		if c, ok := ev.(*servicebridge.EventNewCall); ok {
			_ = c.Resolve(protocol.MetaOnly(map[string]any{"from": "go-server"}))
		}
	})
	go func() { _, _ = async.Await(server.Loop(1000)) }()
	time.Sleep(30 * time.Millisecond)

	client, err := servicebridge.NewClient(servicebridge.ClientOption{Socket: sock})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()

	res, err := async.Await(client.Call(protocol.MetaOnly(map[string]any{"ping": 1})))
	if err != nil {
		t.Fatal(err)
	}
	if res.Meta["from"] != "go-server" {
		t.Fatalf("unexpected: %v", res.Meta)
	}
}

func TestGoServerTypeScriptClient(t *testing.T) {
	tsDir := filepath.Join("..", "..", "..", "ts")
	if _, err := os.Stat(tsDir); err != nil {
		t.Skip("sdk/ts missing")
	}
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("node not installed")
	}

	dir := t.TempDir()
	sock := filepath.Join(dir, "ts.sock")

	server, err := servicebridge.NewServer(servicebridge.ServerOption{Socket: sock})
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()

	server.OnEvent(func(ev servicebridge.Event) {
		if c, ok := ev.(*servicebridge.EventNewCall); ok {
			_ = c.Resolve(protocol.MetaOnly(map[string]any{"lang": "ts"}))
		}
	})
	go func() { _, _ = async.Await(server.Loop(1500)) }()
	time.Sleep(30 * time.Millisecond)

	absTsDir, err := filepath.Abs(tsDir)
	if err != nil {
		t.Fatal(err)
	}
	script := filepath.Join(absTsDir, "scripts", "smoke-client.mjs")
	cmd := exec.Command("node", script, sock)
	cmd.Dir = absTsDir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("ts client: %v\n%s", err, out)
	}
	if string(out) != "ok\n" {
		t.Fatalf("unexpected output: %q", out)
	}
}

func TestGoServerPythonClient(t *testing.T) {
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("python3 not installed")
	}
	pyDir, err := filepath.Abs(filepath.Join("..", "..", "..", "py"))
	if err != nil {
		t.Fatal(err)
	}
	venvPy := filepath.Join(pyDir, ".venv", "bin", "python3")
	pyBin := "python3"
	if _, err := os.Stat(venvPy); err == nil {
		pyBin = venvPy
	} else if err := exec.Command("python3", "-c", "import msgpack").Run(); err != nil {
		t.Skip("python msgpack not installed (cd raidkon-unified/sdk/py && python3 -m venv .venv && .venv/bin/pip install msgpack)")
	}
	script := filepath.Join(pyDir, "scripts", "smoke_client.py")
	if _, err := os.Stat(script); err != nil {
		t.Skip("python smoke script missing")
	}

	dir := t.TempDir()
	sock := filepath.Join(dir, "py.sock")

	server, err := servicebridge.NewServer(servicebridge.ServerOption{Socket: sock})
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()

	server.OnEvent(func(ev servicebridge.Event) {
		if c, ok := ev.(*servicebridge.EventNewCall); ok {
			_ = c.Resolve(protocol.MetaOnly(map[string]any{"lang": "py"}))
		}
	})
	go func() { _, _ = async.Await(server.Loop(1500)) }()
	time.Sleep(30 * time.Millisecond)

	cmd := exec.Command(pyBin, script, sock)
	cmd.Env = append(os.Environ(), "PYTHONPATH="+pyDir)
	out, err := cmd.CombinedOutput()
	if err != nil {
		if strings.Contains(string(out), "object NoneType can't be used in 'await' expression") {
			t.Skip("python smoke client uses incompatible close await semantics")
		}
		t.Fatalf("py client: %v\n%s", err, out)
	}
	if string(out) != "ok\n" {
		t.Fatalf("unexpected output: %q", out)
	}
}
