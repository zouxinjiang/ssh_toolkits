package main

import (
	"github.com/gliderlabs/ssh"
	"os"
	"syscall"
	"time"
)

func handleResize(sshPty ssh.Pty, winCh <-chan ssh.Window, ptmx *os.File) {

}

func getAccessTime(stat os.FileInfo) time.Time {
	switch val := stat.Sys().(type) {
	case *syscall.Win32FileAttributeData:
		return time.Unix(val.LastAccessTime.Nanoseconds()/1000000000, 0)
	}
	return time.Now()
}
