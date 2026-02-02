package main

import (
	"github.com/creack/pty"
	"github.com/gliderlabs/ssh"
	"os"
	"syscall"
	"time"
)

func handleResize(sshPty ssh.Pty, winCh <-chan ssh.Window, ptmx *os.File) {
	_ = pty.Setsize(ptmx, &pty.Winsize{
		Rows: uint16(sshPty.Window.Height),
		Cols: uint16(sshPty.Window.Width),
		X:    0,
		Y:    0,
	})
	go func() {
		for w := range winCh {
			_ = pty.Setsize(ptmx, &pty.Winsize{
				Rows: uint16(w.Height),
				Cols: uint16(w.Width),
			})
		}
	}()
}

func getAccessTime(stat os.FileInfo) time.Time {
	switch val := stat.Sys().(type) {
	case syscall.Stat_t:
		return time.Unix(val.Atim.Sec, 0)
	}
	return time.Now()
}
