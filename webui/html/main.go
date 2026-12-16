package htmldata

import "embed"

//go:embed index.html static/app.js static/styles.css static/landscape.svg static/nwt.jpg static/lff.jpg static/icons/*.svg static/pdf-reader.mjs static/pdfjs
var Files embed.FS
