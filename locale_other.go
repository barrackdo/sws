//go:build !windows

package main

import (
	"os"
	"strings"
)

func systemLanguage() string {
	for _, name := range []string{"LC_ALL", "LC_MESSAGES", "LANG", "LANGUAGE"} {
		locale := strings.ToLower(os.Getenv(name))
		if strings.HasPrefix(locale, "ja") {
			return "ja"
		}
		if locale != "" {
			return "en"
		}
	}
	return "en"
}
