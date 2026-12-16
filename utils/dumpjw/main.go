package main

import (
	"github.com/dorianjunior/jwapi/helpers"
	"github.com/dorianjunior/jwapi/libjw"
	"log"
)

func main() {
	if err := helpers.DBInit(helpers.GetDataDir()); err != nil {
		log.Fatal(err)
	}
	defer helpers.DBClose()
	if err := libjw.GetCatalog(false); err != nil {
		log.Fatal(err)
	}
	pubs, err := libjw.Catalog(0)
	if err != nil {
		log.Fatal(err)
	}
	for _, p := range pubs {
		if p.IssueTagNumber == 0 {
			if _, err := libjw.GetPublication(p.KeySymbol, "E", "EPUB", ""); err != nil {
				log.Print(err)
			}
		}
	}
}
