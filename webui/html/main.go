package htmldata

import "embed"

//go:embed index.html static/app.js static/styles.css static/landscape.svg static/pdf-reader.mjs static/pdfjs
var Files embed.FS
