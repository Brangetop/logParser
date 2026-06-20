package main

import (
	"fmt"
	"io"
	"net/http"
	"strings"
)

func main() {
	resp, err := http.Get("https://toscrape.com")
	if err != nil {
		fmt.Println("An error occured, ", err)
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Println("An error occured, ", err)
	}

	htmlContent := string(bodyBytes)
	bodySize := len(bodyBytes) / 1024.0
	linkCount := strings.Count(htmlContent, "href=")

	fmt.Println("Body size, KB: ", bodySize, "href tag count: ", linkCount)
}
