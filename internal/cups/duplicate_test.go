package cups

import (
	"reflect"
	"strings"
	"testing"
)

func TestCheckDuplicateRequest(t *testing.T) {
	printers := []Printer{
		{Name: "Office", URI: "ipp://10.0.0.5/ipp/print"},
		{Name: "Floor2"},
		{Name: "AllPrinters", IsClass: true},
	}
	cases := []struct {
		name, source, newName, uri string
		want                       DuplicateErrorKind
		ok                         bool
	}{
		{"plain copy", "Office", "Office_copy", "", 0, true},
		{"different address", "Office", "Office_copy", "ipp://10.0.0.6/ipp/print", 0, true},
		{"missing source", "Nope", "Office_copy", "", DuplicateNotFound, false},
		{"source name matched exactly", "office", "Office_copy", "", DuplicateNotFound, false},
		{"name taken", "Office", "Floor2", "", DuplicateExists, false},
		{"name taken, other case", "Office", "FLOOR2", "", DuplicateExists, false},
		{"case-only change of the source", "Office", "office", "", DuplicateExists, false},
		{"class", "AllPrinters", "Copy", "", DuplicateInvalid, false},
		{"bad new name", "Office", "has space", "", DuplicateInvalid, false},
		{"flag as new name", "Office", "-x", "", DuplicateInvalid, false},
		{"empty new name", "Office", "", "", DuplicateInvalid, false},
		{"bad address", "Office", "Office_copy", "file:///etc/shadow", DuplicateInvalid, false},
	}
	for _, c := range cases {
		src, err := checkDuplicateRequest(printers, c.source, c.newName, c.uri)
		if c.ok {
			if err != nil || src == nil || src.Name != c.source {
				t.Errorf("%s: unexpected result %v %v", c.name, src, err)
			}
			continue
		}
		kind, isDup := IsDuplicateError(err)
		if !isDup || kind != c.want {
			t.Errorf("%s: got %v (kind %v), want kind %v", c.name, err, kind, c.want)
		}
	}
}

func TestDuplicatePrinterArgs(t *testing.T) {
	got := duplicatePrinterArgs(duplicateSpec{
		Name:        "Copy",
		URI:         "ipp://10.0.0.5/ipp/print",
		PPDPath:     "/private/etc/cups/ppd/Office.ppd",
		Description: "Front desk",
		Location:    "Level 2",
		Shared:      true,
		Attrs: map[string]string{
			"printer-error-policy":         "retry-job",
			"printer-op-policy":            "default",
			"job-sheets-default":           "none,none",
			"job-k-limit":                  "0",
			"port-monitor":                 "none",
			"requesting-user-name-allowed": "alice,@staff",
			"printer-info":                 "ignored here",
			"job-quota-period":             "no-value",
		},
	})
	want := []string{
		"-p", "Copy", "-v", "ipp://10.0.0.5/ipp/print", "-E",
		"-D", "Front desk", "-L", "Level 2",
		"-o", "printer-is-shared=true",
		"-P", "/private/etc/cups/ppd/Office.ppd",
		"-o", "printer-error-policy=retry-job",
		"-o", "printer-op-policy=default",
		"-o", "job-sheets-default=none,none",
		"-o", "job-k-limit=0",
		"-u", "allow:alice,@staff",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("args:\n got %q\nwant %q", got, want)
	}

	// A queue with no PPD, description or location, and a deny list.
	got = duplicatePrinterArgs(duplicateSpec{
		Name:  "Raw2",
		URI:   "socket://10.0.0.9:9100",
		Attrs: map[string]string{"requesting-user-name-denied": "guest", "printer-error-policy": "-bad"},
	})
	want = []string{"-p", "Raw2", "-v", "socket://10.0.0.9:9100", "-E", "-o", "printer-is-shared=false", "-u", "deny:guest"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("raw args:\n got %q\nwant %q", got, want)
	}
}

const sampleQueueAttrs = `"/dev/stdin":
    Get-Printer-Attributes:
        attributes-charset (charset) = utf-8
        printer-uri (uri) = ipp://localhost:631/printers/Office
    /dev/stdin                                                           [PASS]
        RECEIVED: 8278 bytes in response
        status-code = successful-ok (successful-ok)
        attributes-charset (charset) = utf-8
        printer-config-change-time (integer) = 1796707883
        printer-error-policy (nameWithoutLanguage) = stop-printer
        printer-is-shared (boolean) = true
        printer-more-info (uri) = http://localhost:631/printers/Office
        printer-state-message (textWithoutLanguage) = 
        printer-name (nameWithoutLanguage) = Office
        printer-info (textWithoutLanguage) = Front desk, level 2
        job-sheets-default (1setOf nameWithoutLanguage) = none,none
        device-uri (uri) = ipp://10.0.0.5/ipp/print
`

func TestParseQueueAttributes(t *testing.T) {
	attrs := parseQueueAttributes(sampleQueueAttrs)
	want := map[string]string{
		"attributes-charset":         "utf-8",
		"printer-config-change-time": "1796707883",
		"printer-error-policy":       "stop-printer",
		"printer-is-shared":          "true",
		"printer-more-info":          "http://localhost:631/printers/Office",
		"printer-state-message":      "",
		"printer-name":               "Office",
		"printer-info":               "Front desk, level 2",
		"job-sheets-default":         "none,none",
		"device-uri":                 "ipp://10.0.0.5/ipp/print",
	}
	if !reflect.DeepEqual(attrs, want) {
		t.Errorf("got %#v", attrs)
	}
	if _, ok := attrs["printer-uri"]; ok {
		t.Error("the request echo must not be read as an attribute of the queue")
	}
}

func TestDiffQueueAttributes(t *testing.T) {
	source := map[string]string{
		"printer-name":                    "Office",
		"printer-uuid":                    "urn:uuid:1",
		"printer-more-info":               "http://localhost:631/printers/Office",
		"printer-supply-info-uri":         "http://localhost:631/printers/Office?supplies",
		"printer-state-change-time":       "100",
		"printer-config-change-date-time": "2026-01-01T00:00:00Z",
		"marker-levels":                   "50",
		"printer-type":                    "2109508",
		"printer-info":                    "Front desk",
		"printer-error-policy":            "retry-job",
		"sides-default":                   "two-sided-long-edge",
		"device-uri":                      "ipp://10.0.0.5/ipp/print",
		"job-hold-until-default":          "no-hold",
		"auth-info-required":              "username,password",
	}
	cp := map[string]string{
		"printer-name":                    "Copy",
		"printer-uuid":                    "urn:uuid:2",
		"printer-more-info":               "http://localhost:631/printers/Copy",
		"printer-supply-info-uri":         "http://localhost:631/printers/Copy?supplies",
		"printer-state-change-time":       "200",
		"printer-config-change-date-time": "2026-02-02T00:00:00Z",
		"marker-levels":                   "40",
		"printer-type":                    "2109444",
		"printer-info":                    "Front desk",
		"printer-error-policy":            "stop-printer",
		"sides-default":                   "one-sided",
		"device-uri":                      "ipp://10.0.0.6/ipp/print",
		"job-hold-until-default":          "no-hold",
		"extra-in-copy":                   "x",
	}

	diffs := diffQueueAttributes(source, cp, "Office", "Copy", map[string]bool{"device-uri": true})
	var names []string
	for _, d := range diffs {
		names = append(names, d.Name)
	}
	want := []string{"auth-info-required", "extra-in-copy", "printer-error-policy", "sides-default"}
	if !reflect.DeepEqual(names, want) {
		t.Fatalf("differences: got %v, want %v", names, want)
	}

	// Without the ignore, a changed address is reported.
	diffs2 := diffQueueAttributes(source, cp, "Office", "Copy", nil)
	found := false
	for _, d := range diffs2 {
		found = found || d.Name == "device-uri"
	}
	if !found {
		t.Error("a different address should be reported unless the admin chose it")
	}

	// Only server-side defaults are repaired.
	if fix := repairableSettings(diffs); !reflect.DeepEqual(fix, map[string]string{"sides-default": "two-sided-long-edge"}) {
		t.Errorf("repair: %v", fix)
	}

	// A port monitor set by hand on the original is repaired; "none" can't be set.
	pm := repairableSettings([]attrDifference{
		{Name: "port-monitor", Source: "tbcp", Copy: "none"},
		{Name: "copies-default", Source: "no-value", Copy: "1"},
	})
	if !reflect.DeepEqual(pm, map[string]string{"port-monitor": "tbcp"}) {
		t.Errorf("port monitor repair: %v", pm)
	}
	if pm := repairableSettings([]attrDifference{{Name: "port-monitor", Source: "none", Copy: "tbcp"}}); len(pm) != 0 {
		t.Errorf("port monitor none must not be set: %v", pm)
	}

	msg := describeDifference(diffs[0])
	if !strings.Contains(msg, "auth-info-required") || !strings.Contains(msg, "not set") {
		t.Errorf("message: %s", msg)
	}

	if d := diffQueueAttributes(source, source, "Office", "Office2", nil); len(d) != 0 {
		t.Errorf("identical settings reported as different: %v", d)
	}
}

func TestCopyNotes(t *testing.T) {
	src := newFakeSource()
	m := NewAccessoryManager(src, nil)
	if _, err := m.Set("Q", map[string]string{"OptStapler": "True"}, true); err != nil {
		t.Fatal(err)
	}

	// The copy is a new queue with the source's PPD and its own uuid.
	src.queuePPD["Dup"] = src.queuePPD["Q"]
	src.uuids = map[string]string{"Dup": "urn:uuid:dup-1"}
	// A note left by an earlier queue called "Dup" must not survive.
	if err := m.Store.Update("Dup", []AccessoryOverride{{Option: "OptHolePunch", Value: "True", QueueUUID: "urn:uuid:old"}}, nil); err != nil {
		t.Fatal(err)
	}

	if err := m.CopyNotes("Q", "Dup"); err != nil {
		t.Fatal(err)
	}

	notes, _ := m.Store.ForQueue("Dup")
	if len(notes) != 1 || notes["OptStapler"].QueueUUID != "urn:uuid:dup-1" || notes["OptStapler"].Value != "True" || notes["OptStapler"].Queue != "Dup" {
		t.Errorf("copied notes: %+v", notes)
	}
	rep, err := m.Report("Dup")
	if err != nil {
		t.Fatal(err)
	}
	if o := optionByKey(t, rep, "OptStapler"); o.Source != AccessorySourceManual || rep.IgnoredNotes != 0 {
		t.Errorf("copy should show the value as set manually: %+v ignored=%d", o, rep.IgnoredNotes)
	}

	// The source keeps its own notes.
	if orig, _ := m.Store.ForQueue("Q"); len(orig) != 1 || orig["OptStapler"].QueueUUID != "urn:uuid:q" {
		t.Errorf("source notes changed: %+v", orig)
	}

	// Nothing to copy: the store isn't touched.
	if err := m.CopyNotes("Other", "Dup2"); err != nil {
		t.Fatal(err)
	}
	if n, _ := m.Store.ForQueue("Dup2"); len(n) != 0 {
		t.Errorf("unexpected notes: %+v", n)
	}
}

func TestMockAdapterDuplicatePrinter(t *testing.T) {
	m := NewMockAdapter()
	const source = "Office_LaserJet_Pro"
	before, _ := m.GetPrinter(source)
	beforeCopy := *before

	// Set an accessory by hand on the source first.
	rep, err := m.GetAccessories(source)
	if err != nil || len(rep.Options) == 0 {
		t.Fatalf("source accessories: %+v %v", rep, err)
	}
	o := rep.Options[0]
	other := o.Choices[0].Name
	if other == o.Value {
		other = o.Choices[1].Name
	}
	if _, err := m.SetAccessories(source, map[string]string{o.Key: other}, true); err != nil {
		t.Fatal(err)
	}

	warnings, err := m.DuplicatePrinter(source, DuplicatePrinterParams{NewName: " Office_Copy "})
	if err != nil || len(warnings) != 0 {
		t.Fatalf("duplicate: %v %v", warnings, err)
	}
	cp, err := m.GetPrinter("Office_Copy")
	if err != nil {
		t.Fatal(err)
	}
	if cp.URI != beforeCopy.URI || cp.Info != beforeCopy.Info || cp.Location != beforeCopy.Location || cp.IsShared != beforeCopy.IsShared {
		t.Errorf("copy differs from source: %+v", cp)
	}
	if cp.IsDefault || cp.QueuedJobsCount != 0 {
		t.Errorf("copy must not be default or have jobs: %+v", cp)
	}

	after, _ := m.GetPrinter(source)
	if after.Name != source || !after.IsDefault || after.URI != beforeCopy.URI || after.QueuedJobsCount != beforeCopy.QueuedJobsCount {
		t.Errorf("source changed: %+v", after)
	}

	// The manual accessory value and its note carry over.
	repCopy, err := m.GetAccessories("Office_Copy")
	if err != nil {
		t.Fatal(err)
	}
	if oc := optionByKey(t, repCopy, o.Key); oc.Value != other || oc.Source != AccessorySourceManual {
		t.Errorf("copy accessory: %+v", oc)
	}

	// Changing the copy's options leaves the source alone.
	if err := m.SetPrinterOptions("Office_Copy", map[string]string{"PageSize": "A4"}); err != nil {
		t.Fatal(err)
	}
	srcOpts, _ := m.GetPrinterOptions(source)
	cpOpts, _ := m.GetPrinterOptions("Office_Copy")
	value := func(r *PrinterOptionsResponse) string {
		for _, opt := range r.General {
			if opt.Key == "PageSize" {
				return opt.CurrentValue
			}
		}
		return ""
	}
	if value(cpOpts) != "A4" || value(srcOpts) == "A4" {
		t.Errorf("options are shared between source (%q) and copy (%q)", value(srcOpts), value(cpOpts))
	}

	// A different address goes to the copy only.
	if _, err := m.DuplicatePrinter(source, DuplicatePrinterParams{NewName: "Office_Other", URI: "ipp://192.168.1.77/ipp/print"}); err != nil {
		t.Fatal(err)
	}
	if p, _ := m.GetPrinter("Office_Other"); p.URI != "ipp://192.168.1.77/ipp/print" {
		t.Errorf("address not used: %+v", p)
	}
	if p, _ := m.GetPrinter(source); p.URI != beforeCopy.URI {
		t.Errorf("source address changed: %+v", p)
	}

	// Refusals change nothing.
	if _, err := m.DuplicatePrinter(source, DuplicatePrinterParams{NewName: "office_copy"}); err == nil {
		t.Error("a name that differs only by case must be refused")
	}
}

func TestParseSharedQueues(t *testing.T) {
	out := `"/dev/stdin":
    CUPS-Get-Printers:
        attributes-charset (charset) = utf-8
        requested-attributes (1setOf keyword) = printer-name,printer-is-shared
    /dev/stdin                                                           [PASS]
        RECEIVED: 2674 bytes in response
        status-code = successful-ok (successful-ok)
        attributes-charset (charset) = utf-8
        attributes-natural-language (naturalLanguage) = en
        printer-is-shared (boolean) = false
        printer-name (nameWithoutLanguage) = Office
        -- separator --
        printer-is-shared (boolean) = true
        printer-name (nameWithoutLanguage) = Demo2_\[Mac.local](Mobility)
        -- separator --
        printer-name (nameWithoutLanguage) = Shared_Name_First
        printer-is-shared (boolean) = true
`
	got := ParseSharedQueues(out)
	want := map[string]bool{"Office": false, "Demo2_[Mac.local](Mobility)": true, "Shared_Name_First": true}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	if len(ParseSharedQueues("")) != 0 || len(ParseSharedQueues("ipptool: unable to connect")) != 0 {
		t.Error("no response should give no queues")
	}
}

func TestIsSafeArgument(t *testing.T) {
	for v, want := range map[string]bool{
		"Out of toner; call IT & wait": true,
		"Paused [by admin] \"today\"":  true,
		"修理中":                          true,
		"":                             false,
		"-r":                           false,
		"two\nlines":                   false,
		"tab\there":                    false,
		strings.Repeat("x", 256):       false,
	} {
		if got := isSafeArgument(v); got != want {
			t.Errorf("isSafeArgument(%q) = %v, want %v", v, got, want)
		}
	}
}
