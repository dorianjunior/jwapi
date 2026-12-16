package main

import (
	"github.com/dorianjunior/jwapi/gui"
	"github.com/dorianjunior/jwapi/helpers"
	"github.com/dorianjunior/jwapi/webui"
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
	gui.Start()
}
