package main

import (
	"fmt"
	"github.com/dorianjunior/jwapi/libjw"
)

func main() {
	for _, lang := range libjw.GetLanguages().Languages {
		fmt.Println(lang.Langcode, lang.VernacularName)
	}
}
