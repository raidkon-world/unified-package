package cross_test

import (
	"os"
	"testing"

	"zetep/module-data-bridge/ext/raidkon-unified/sdk/go/src/fs/ufsr"
)

const defaultPHPFixture = "/var/www/zetep/zetep-workspace/server/module-data-bridge/php-crypt/tests/glob/stub-ufsr/app.ufsr"

func phpFixturePath() string {
	if override := os.Getenv("RAIDKON_UFSR_FIXTURE"); override != "" {
		return override
	}
	return defaultPHPFixture
}

func TestPHPFixtureCrossReadGlob(t *testing.T) {
	if os.Getenv("SKIP_UFSR_FIXTURE") == "1" {
		t.Skip("SKIP_UFSR_FIXTURE=1")
	}
	path := phpFixturePath()
	if _, err := os.Stat(path); err != nil {
		t.Skipf("fixture missing: %s", path)
	}
	u, err := ufsr.FromFile(path, ufsr.PackMount, false)
	if err != nil {
		t.Fatal(err)
	}
	it := u.Entities(ufsr.PackMount)
	foundFile := false
	for it.Next() {
		cur := it.Current()
		if cur == nil {
			continue
		}
		info := u.GetInfo(cur.String())
		if info != nil && info.IsFile() {
			if c := u.GetContent(cur.String(), nil); c != nil && len(*c) > 0 {
				foundFile = true
				break
			}
		}
	}
	if !foundFile {
		t.Fatal("glob app.ufsr must expose readable file content via Go reader")
	}
}
