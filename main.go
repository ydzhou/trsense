package main

import (
	"net/http"

	trsense "github.com/ydzhou/trsense/internal"
)

func main() {

	fs := http.FileServer(http.Dir("./static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	s := trsense.Trsense{}
	s.Run()
}
