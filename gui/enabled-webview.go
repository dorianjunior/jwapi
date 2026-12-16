//go:build guiwebview
// +build guiwebview

package gui

import (
	"strconv"

	"github.com/dorianjunior/jwapi/webui"
	"github.com/webview/webview_go"
)

func Start() {
	w := webview.New(false)
	defer w.Destroy()
	w.SetTitle("JW Study")
	w.SetSize(800, 600, webview.HintNone)
	w.Navigate("http://127.0.0.1:" + strconv.Itoa(webui.Port))
	w.Run()
}
