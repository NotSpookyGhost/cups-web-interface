package cups

import (
	"os"
	"os/exec"
	"strings"
)

// cupsLocale is the locale every CUPS tool is run with.
const cupsLocale = "en_US.UTF-8"

// cupsLocaleVars are set on every CUPS command.
//
// This app reads the text the CUPS tools print ("scheduler is running",
// "device for X: ..."), and the tools translate that text into the user's
// language. On macOS they take the language from the system preference and
// ignore LANG and LC_ALL unless SOFTWARE is also set (cupsd sets SOFTWARE for
// its own helpers, and the CUPS library treats that as "trust LANG"). Without
// these, a Mac set to Swedish, German, Japanese... shows no queues at all.
// LC_ALL is set as well for systems where the tools follow the usual rules.
var cupsLocaleVars = map[string]string{
	"SOFTWARE": "CUPS",
	"LANG":     cupsLocale,
	"LC_ALL":   cupsLocale,
}

// cupsEnviron returns base with the CUPS locale variables replaced or added.
// Everything else (PATH, HOME, ...) is kept.
func cupsEnviron(base []string) []string {
	env := make([]string, 0, len(base)+len(cupsLocaleVars))
	for _, kv := range base {
		name, _, _ := strings.Cut(kv, "=")
		// LANGUAGE and LC_MESSAGES would override LANG on some systems.
		if _, set := cupsLocaleVars[name]; set || name == "LANGUAGE" || name == "LC_MESSAGES" {
			continue
		}
		env = append(env, kv)
	}
	for _, name := range []string{"SOFTWARE", "LANG", "LC_ALL"} {
		env = append(env, name+"="+cupsLocaleVars[name])
	}
	return env
}

// withCUPSLocale makes a CUPS tool print in English whatever the system
// language is. Use it on every command that runs a CUPS tool.
func withCUPSLocale(cmd *exec.Cmd) *exec.Cmd {
	cmd.Env = cupsEnviron(os.Environ())
	return cmd
}
