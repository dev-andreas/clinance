package withdrawtarget

import (
	"testing"

	ucli "github.com/urfave/cli/v3"
)

func TestParseWithdrawalMode(t *testing.T) {
	tests := []struct {
		input   string
		want    withdrawalMode
		wantErr bool
	}{
		{input: "abs", want: withdrawalMode{interval: 1}},
		{input: "abs:1m", want: withdrawalMode{interval: 1}},
		{input: "abs:1y", want: withdrawalMode{interval: 12}},
		{input: "rel", want: withdrawalMode{relative: true, interval: 1, reference: 12}},
		{input: "rel:1m:1y", want: withdrawalMode{relative: true, interval: 1, reference: 12}},
		{input: "rel:3m:1y", want: withdrawalMode{relative: true, interval: 3, reference: 12}},
		{input: "", wantErr: true},
		{input: "1000", wantErr: true},
		{input: "abs:", wantErr: true},
		{input: "abs:0m", wantErr: true},
		{input: "abs:1y:1m", wantErr: true},
		{input: "rel:4%", wantErr: true},
		{input: "rel:1m", wantErr: true},
		{input: "rel:1m:0m", wantErr: true},
		{input: "rel:1m:1y:2m", wantErr: true},
		{input: "foo", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got, err := parseWithdrawalMode(tt.input)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error, got %+v", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Errorf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}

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
		"withdrawal-mode":     "",
		"withdrawal-increase": "0%",
		"format":              "table",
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

	for _, forbidden := range []string{"duration", "stop-at", "withdrawal"} {
		if _, ok := got[forbidden]; ok {
			t.Errorf("unexpected flag %q", forbidden)
		}
	}
}
