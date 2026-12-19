//go:build windows

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"unsafe"
)

// openAppWindow: Edge → Chrome の順に探し、アドレスバーの無いアプリ用ウィンドウで開く。
// どちらも無ければ既定のブラウザで開く。
func openAppWindow(url string) {
	for _, exe := range browserCandidates() {
		if _, err := os.Stat(exe); err == nil {
			cmd := exec.Command(exe, "--app="+url, "--start-maximized")
			if cmd.Start() == nil {
				go cmd.Wait() // 終了を待つ(ゾンビ防止)。アプリの終了は接続の有無で判断する
				return
			}
		}
	}
	// 既定のブラウザ(通常のタブ)で開く
	cmd := exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	if cmd.Start() != nil {
		showError("相見積もり比較アプリ", "ブラウザを開けませんでした。\nEdge か Chrome で次のアドレスを開いてください:\n"+url)
	}
}

func browserCandidates() []string {
	var out []string
	pf86 := os.Getenv("ProgramFiles(x86)")
	pf := os.Getenv("ProgramFiles")
	local := os.Getenv("LocalAppData")
	for _, base := range []string{pf86, pf, local} {
		if base != "" {
			out = append(out, filepath.Join(base, "Microsoft", "Edge", "Application", "msedge.exe"))
		}
	}
	for _, base := range []string{pf, pf86, local} {
		if base != "" {
			out = append(out, filepath.Join(base, "Google", "Chrome", "Application", "chrome.exe"))
		}
	}
	return out
}

// showError: 黒い画面を出さないアプリなので、困った時はメッセージの小窓で知らせる
func showError(title, msg string) {
	user32 := syscall.NewLazyDLL("user32.dll")
	box := user32.NewProc("MessageBoxW")
	t, _ := syscall.UTF16PtrFromString(title)
	m, _ := syscall.UTF16PtrFromString(msg)
	const mbIconError = 0x10
	box.Call(0, uintptr(unsafe.Pointer(m)), uintptr(unsafe.Pointer(t)), mbIconError)
}
