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

func convertFileToHtml(filePath string, t *template.Template) {
	fileContents, err := ioutil.ReadFile(filePath)
	if err != nil {
		panic(err)
	}
	
	fileName := strings.TrimSuffix(filePath, ".txt")
	htmlFileName := fileName + ".html"

	page := Page{
		TextFilePath: filePath,
		TextFileName: fileName,
		HTMLPagePath: htmlFileName,
		Content:      string(fileContents),
	}

	newFile, err := os.Create(page.HTMLPagePath)
	if err != nil {
		panic(err)
	}

	t.Execute(newFile, page)
}

func convertDirectory(directory string, t *template.Template) {
	files, err := ioutil.ReadDir(directory)
	if err != nil {
		panic(err)
	}
	
	for _, file := range files {
		if file.IsDir() {
			convertDirectory(directory + "/" + file.Name(), t)
		} else {
			if strings.HasSuffix(file.Name(), ".txt") {
				convertFileToHtml(directory + "/" + file.Name(), t)
			}
		}
	}
}


func main() {
	filePath := flag.String("file", "", "The path to the text file to be converted to an HTML page.")
	directory := flag.String("dir", "", "The directory to search for text files.")
	flag.Parse()

	t := template.Must(template.New("template.tmpl").ParseFiles("template.tmpl"))

	if *filePath != "" {
		if strings.HasSuffix(*filePath, ".txt") {
			convertFileToHtml(*filePath, t)
		} else {
			panic("File is not a text file")
		}
	} else if *directory != "" {
		convertDirectory(*directory, t)
	} else {
		panic("No file or directory provided")
	}

}
