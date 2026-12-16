//go:build !guibrowser && !guilorca && !guiwebview
// +build !guibrowser,!guilorca,!guiwebview

package gui

import (
	"log"
	"os"
	"os/signal"
	"syscall"
)

func Start() {

	cancelChan := make(chan os.Signal, 1)
	signal.Notify(cancelChan, syscall.SIGTERM, syscall.SIGINT)
	sig := <-cancelChan
	log.Printf("[gui] Caught SIGTERM %v, exiting", sig)
}
