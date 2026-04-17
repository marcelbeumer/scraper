package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/gocolly/colly/v2"
)

type Bookmark struct {
	URL         string `json:"url"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Image       string `json:"image"`
	SiteName    string `json:"site_name"`
	Author      string `json:"author"`
	Type        string `json:"type"`
	Favicon     string `json:"favicon"`
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: scraper <url>")
		os.Exit(1)
	}

	url := os.Args[1]
	b := Bookmark{URL: url}

	c := colly.NewCollector()

	c.OnHTML("title", func(e *colly.HTMLElement) {
		if b.Title == "" {
			b.Title = e.Text
		}
	})

	c.OnHTML("meta", func(e *colly.HTMLElement) {
		prop := e.Attr("property")
		name := e.Attr("name")
		content := e.Attr("content")

		switch {
		case prop == "og:title":
			b.Title = content
		case prop == "og:description":
			b.Description = content
		case prop == "og:image":
			b.Image = content
		case prop == "og:site_name":
			b.SiteName = content
		case prop == "og:type":
			b.Type = content
		case name == "description" && b.Description == "":
			b.Description = content
		case name == "author":
			b.Author = content
		}
	})

	c.OnHTML("link[rel='icon'], link[rel='shortcut icon']", func(e *colly.HTMLElement) {
		b.Favicon = e.Request.AbsoluteURL(e.Attr("href"))
	})

	if err := c.Visit(url); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(b); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}
