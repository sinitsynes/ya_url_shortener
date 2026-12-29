package main

import (
	"github.com/sinitsynes/ya_url_shortener/internal/reset"
)

func main() {
	if err := reset.Generate("./..."); err != nil {
		panic(err)
	}
}
