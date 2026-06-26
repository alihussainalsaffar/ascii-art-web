package main

import (
	"fmt"
	"net/http"

	asciiart "asciiart/funcs"
)

func main() {
	http.HandleFunc("/", asciiart.RouteHandler)
	
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("../../frontend/static"))))

	green := "\033[32m"
	reset := "\033[0m"

	fmt.Print("Server started at ")
	fmt.Println(green + "http://localhost:8080" + reset)
	fmt.Println("➡️  Copy and paste this URL into your browser to access the ASCII Art Generator")

	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		panic("Server error: " + err.Error())
	}
}
