package cups

import (
	"os/exec"
	"reflect"
	"testing"
)

func TestCUPSEnviron(t *testing.T) {
	got := cupsEnviron([]string{
		"PATH=/usr/bin:/bin",
		"LANG=sv_SE.UTF-8",
		"LC_ALL=sv_SE.UTF-8",
		"LC_MESSAGES=sv_SE.UTF-8",
		"LANGUAGE=sv:en",
		"SOFTWARE=something",
		"HOME=/Users/x",
		"LC_CTYPE=UTF-8",
		"ODD",
	})
	want := []string{
		"PATH=/usr/bin:/bin",
		"HOME=/Users/x",
		"LC_CTYPE=UTF-8",
		"ODD",
		"SOFTWARE=CUPS",
		"LANG=en_US.UTF-8",
		"LC_ALL=en_US.UTF-8",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("environment:\n got %q\nwant %q", got, want)
	}

	// Nothing to replace: the variables are added.
	got = cupsEnviron([]string{"PATH=/bin"})
	want = []string{"PATH=/bin", "SOFTWARE=CUPS", "LANG=en_US.UTF-8", "LC_ALL=en_US.UTF-8"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("environment from empty: got %q", got)
	}
}

func TestWithCUPSLocaleSetsEnvironment(t *testing.T) {
	cmd := withCUPSLocale(exec.Command("lpstat", "-r"))
	found := map[string]bool{}
	for _, kv := range cmd.Env {
		found[kv] = true
	}
	for _, kv := range []string{"SOFTWARE=CUPS", "LANG=en_US.UTF-8", "LC_ALL=en_US.UTF-8"} {
		if !found[kv] {
			t.Errorf("%s missing from the command's environment", kv)
		}
	}
	if len(cmd.Env) < 4 {
		t.Error("the inherited environment (PATH, HOME, ...) must be kept")
	}
}

// What `lpstat -p -d -v -a` prints on a Mac whose system language is Swedish.
// The parser reads English, so this must not be what it is given: every CUPS
// command is run through withCUPSLocale to get the English text below.
const swedishStatus = `skrivare Marketing är overksam.  aktiverad sedan mån 16 nov. 16:01:09 2026
förvalt systemmål: Marketing
enhet för Marketing: ipp://10.0.0.5/ipp/print
Marketing tar emot förfrågningar sedan mån 16 nov. 16:01:09 2026
`

const englishStatus = `printer Marketing is idle.  enabled since Mon Nov 16 16:01:09 2026
system default destination: Marketing
device for Marketing: ipp://10.0.0.5/ipp/print
Marketing accepting requests since Mon Nov 16 16:01:09 2026
`

func TestParseCombinedStatusNeedsEnglish(t *testing.T) {
	if p := ParseCombinedStatus(swedishStatus, "")["Marketing"]; p != nil && p.URI != "" {
		t.Fatal("the parser now reads Swedish; this test and the forced locale need another look")
	}
	p := ParseCombinedStatus(englishStatus, "")["Marketing"]
	if p == nil || p.URI != "ipp://10.0.0.5/ipp/print" || !p.IsDefault || !p.AcceptingJobs || p.State != "idle" {
		t.Errorf("English status not parsed: %+v", p)
	}
}
