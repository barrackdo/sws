//go:build windows

package main

import "syscall"

func systemLanguage() string {
	proc := syscall.NewLazyDLL("kernel32.dll").NewProc("GetUserDefaultUILanguage")
	language, _, _ := proc.Call()
	if uint16(language)&0x03ff == 0x0011 {
		return "ja"
	}
	return "en"
}
