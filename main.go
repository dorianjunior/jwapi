package main

import (
	"github.com/dorianjunior/jwapi/gui"
	"github.com/dorianjunior/jwapi/helpers"
	"github.com/dorianjunior/jwapi/webui"
	"io"
	"log"
	"net/http"
	"os"
	"time"
)

var dataDir string

func main() {
	if len(os.Args) == 2 && os.Args[1] == "-healthcheck" {
		client := http.Client{Timeout: 3 * time.Second}
		resp, err := client.Get("http://127.0.0.1:8080/api/ping")
		if err != nil || resp.StatusCode != 200 {
			os.Exit(1)
		}
		resp.Body.Close()
		return
	}
	if dir := os.Getenv("JW_DATA_DIR"); dir != "" {
		dataDir = dir
	}
	if dataDir != "" {
		helpers.SetDataDir(dataDir)
	}
	if err := helpers.DBInit(helpers.GetDataDir()); err != nil {
		log.Fatal(err)
	}
	defer helpers.DBClose()
	if len(helpers.Get("lang")) == 0 {
		if err := helpers.Set("lang", []byte("T")); err != nil {
			log.Fatal(err)
		}
	}
	shutdown, err := webui.Start()
	if err != nil {
		log.Fatal(err)
	}
	defer shutdown()
	if os.Getenv("JW_PARENT_PIPE") == "1" {
		// The Android app waits for this line and holds our stdin open while it lives.
		os.Stdout.WriteString("JW_READY\n")
		go exitWithParent()
	}
	gui.Start()
}

// exitWithParent stops the server when the app dies, so it cannot outlive its access token.
func exitWithParent() {
	io.Copy(io.Discard, os.Stdin)
	log.SetOutput(io.Discard) // The output pipe is gone too; writing to it would kill us before cleanup.
	if self, err := os.FindProcess(os.Getpid()); err == nil {
		self.Signal(os.Interrupt)
	}
}
