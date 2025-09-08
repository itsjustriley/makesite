package main

import (
	"io/ioutil"
	"os"
	"text/template"
)

type Page struct {
	TextFilePath string
	TextFileName string
	HTMLPagePath string
	Content      string
}

func main() {
	fileContents, err := ioutil.ReadFile("first-post.txt")
	if err != nil {
			panic(err)
	}
	filePath := "first-post.txt"
	page := Page{
		TextFilePath: filePath,
		TextFileName: "first-post",
		HTMLPagePath: "first-post.html",
		Content:      string(fileContents),
	}

	t := template.Must(template.New("template.tmpl").ParseFiles("template.tmpl"))

	newFile, err := os.Create("first-post.html")
	if err != nil {
				panic(err)
	}

	t.Execute(newFile, page)
}
