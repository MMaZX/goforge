//go:build windows

package cliutil

import "golang.org/x/sys/windows"

// cpUTF8 is the Windows code page identifier for UTF-8.
const cpUTF8 = 65001

// PrepareConsole makes the Windows console render GoForge output faithfully.
//
// The classic console starts on an OEM code page (850/437), so the raw UTF-8
// bytes GoForge writes — the ✓/✗/… status glyphs and every accented character
// in the Spanish strings — show up as mojibake. It also ignores ANSI escape
// sequences unless the process opts in to virtual-terminal processing, so the
// color codes from color.go would otherwise print literally as "←[32m".
//
// This switches both the output and input code pages to UTF-8 and enables VT
// processing on stdout and stderr. If VT cannot be enabled — an older Windows
// build, or output that is not a real console — color is turned off so no raw
// escape codes leak into the stream.
func PrepareConsole() {
	kernel32 := windows.NewLazySystemDLL("kernel32.dll")
	// Best effort: on the rare host where these fail, UTF-8 text still renders
	// correctly as long as the console font is TrueType (the default since
	// Windows 10), so there is nothing useful to do with an error here.
	_, _, _ = kernel32.NewProc("SetConsoleOutputCP").Call(uintptr(cpUTF8))
	_, _, _ = kernel32.NewProc("SetConsoleCP").Call(uintptr(cpUTF8))

	if !enableVirtualTerminal(windows.Stdout) || !enableVirtualTerminal(windows.Stderr) {
		SetColorEnabled(false)
	}
}

// enableVirtualTerminal turns on ENABLE_VIRTUAL_TERMINAL_PROCESSING for the
// given console handle. It reports true when the handle ends up VT-capable,
// and false only when the handle is a real console whose mode could not be
// changed (a pre-10586 Windows build). A redirected/piped handle has no
// console mode at all and never carries ANSI codes, so it counts as success.
func enableVirtualTerminal(h windows.Handle) bool {
	var mode uint32
	if err := windows.GetConsoleMode(h, &mode); err != nil {
		return true
	}
	if mode&windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING != 0 {
		return true
	}
	return windows.SetConsoleMode(h, mode|windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING) == nil
}
