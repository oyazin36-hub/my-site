//go:build !windows

package main

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
)

// Windows以外(動作確認用)。既定のブラウザで開く
func openAppWindow(url string) {
	opener := "xdg-open"
	if runtime.GOOS == "darwin" {
		opener = "open"
	}
	if err := exec.Command(opener, url).Start(); err != nil {
		fmt.Println("ブラウザで次のアドレスを開いてください:", url)
	}
}

func showError(title, msg string) {
	fmt.Fprintln(os.Stderr, title+": "+msg)
}
