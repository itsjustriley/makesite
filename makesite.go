package main

import (
	"io/ioutil"
	"os"
	"text/template"
	"flag"
	"strings"
)

type Page struct {
	TextFilePath string
	TextFileName string
	HTMLPagePath string
	Content      string
}

func main() {
	filePath := flag.String("file", "first-post.txt", "The path to the text file to be converted to an HTML page.")
	flag.Parse()

	fileContents, err := ioutil.ReadFile(*filePath)
	if err != nil {
			panic(err)
	}

	fileName := strings.TrimSuffix(*filePath, ".txt")
	htmlFileName := fileName + ".html"

	page := Page{
		TextFilePath: *filePath,
		TextFileName: fileName,
		HTMLPagePath: htmlFileName,
		Content:      string(fileContents),
	}

	t := template.Must(template.New("template.tmpl").ParseFiles("template.tmpl"))

	newFile, err := os.Create(htmlFileName)
	if err != nil {
				panic(err)
	}

	t.Execute(newFile, page)
}
