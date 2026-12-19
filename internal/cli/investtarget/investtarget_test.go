package investtarget

import (
	"testing"

	ucli "github.com/urfave/cli/v3"
)

func TestCommandFlags(t *testing.T) {
	cmd := Command()
	got := map[string]*ucli.StringFlag{}
	for _, f := range cmd.Flags {
		sf, ok := f.(*ucli.StringFlag)
		if !ok {
			t.Fatalf("flag %T is not a StringFlag", f)
		}
		got[sf.Name] = sf
	}

	wantDefaults := map[string]string{
		"starting-capital":    "",
		"ending-capital":      "",
		"interest-rate":       "",
		"duration":            "",
		"max-iterations":      "10000",
		"investment-interval": "1m",
		"investment-increase": "0%",
		"format":              "investment",
	}
	if len(got) != len(wantDefaults) {
		t.Fatalf("got %d flags, want %d", len(got), len(wantDefaults))
	}
	for name, wantDefault := range wantDefaults {
		flag, ok := got[name]
		if !ok {
			t.Errorf("missing flag %q", name)
			continue
		}
		if flag.Value != wantDefault {
			t.Errorf("flag %q default = %q, want %q", name, flag.Value, wantDefault)
		}
	}

	for _, forbidden := range []string{"stop-at", "contribution", "contribution-interval", "contribution-increase", "investment"} {
		if _, ok := got[forbidden]; ok {
			t.Errorf("unexpected flag %q", forbidden)
		}
	}
}
