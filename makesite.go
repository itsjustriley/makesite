package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"os"
	"path/filepath"
	"text/template"
	"flag"
	"strings"
	"github.com/russross/blackfriday/v2"
)

const (
	Red   = "\033[31m"
	Green = "\033[32m"
	Reset = "\033[0m"
)

type CharacterSheet struct {
	Name             string                 `json:"name"`
	Level            int                    `json:"level"`
	Class            string                 `json:"class"`
	Race             string                 `json:"race"`
	Background       string                 `json:"background"`
	Stats            AbilityScores          `json:"stats"`
	HitPoints        int                    `json:"hitPoints"`
	ArmorClass       int                    `json:"armorClass"`
	ProficiencyBonus int                    `json:"proficiencyBonus"`
	Proficiencies    Proficiencies          `json:"proficiencies"`
	Spells           []Spell                `json:"spells"`
	ClassFeatures    []Feature              `json:"classFeatures"`
	RacialTraits     []Feature              `json:"racialTraits"`
	Equipment        []string               `json:"equipment"`
	Backstory        string                 `json:"backstory"`
	Notes            string                 `json:"notes"`
	Image            string                 `json:"image,omitempty"`
	ColorPalette     ColorPalette           `json:"colorPalette,omitempty"`
}

type AbilityScores struct {
	Strength     int `json:"strength"`
	Dexterity    int `json:"dexterity"`
	Constitution int `json:"constitution"`
	Intelligence int `json:"intelligence"`
	Wisdom       int `json:"wisdom"`
	Charisma     int `json:"charisma"`
}

type Proficiencies struct {
	Skills       []string `json:"skills"`
	SavingThrows []string `json:"savingThrows"`
	Armor        []string `json:"armor"`
	Weapons      []string `json:"weapons"`
	Tools        []string `json:"tools"`
}

type Spell struct {
	Name        string `json:"name"`
	Level       int    `json:"level"`
	Type        string `json:"type"`
	Description string `json:"description"`
}

type Feature struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type ColorPalette struct {
	Primary   string `json:"primary"`
	Secondary string `json:"secondary"`
	Accent    string `json:"accent"`
	Text      string `json:"text,omitempty"`
}

type Page struct {
	Character     CharacterSheet
	BackstoryHTML string
	FilePath      string
	FileName      string
}

func createHyperlink(url, text string) string {
	return fmt.Sprintf("\033]8;;%s\033\\%s\033]8;;\033\\", url, text)
}

func logError(filePath string, err error) {
	clickablePath := createHyperlink("file://"+filePath, filePath)
	fmt.Printf("%s%s %s: %v%s\n", Red, "❌", clickablePath, err, Reset)
}

func convertJSONToHtml(filePath string, t *template.Template) (int64, error) {
	fileInfo, err := os.Stat(filePath)
	if err != nil {
		logError(filePath, err)
		return 0, err
	}
	fileSize := fileInfo.Size()

	fileContents, err := ioutil.ReadFile(filePath)
	if err != nil {
		logError(filePath, err)
		return 0, err
	}

	var character CharacterSheet
	err = json.Unmarshal(fileContents, &character)
	if err != nil {
		logError(filePath, err)
		return 0, err
	}

	dir := filepath.Dir(filePath)
	fileName := strings.TrimSuffix(filepath.Base(filePath), ".json")
	htmlFileName := filepath.Join(dir, fileName+".html")

	backstoryHTML := string(blackfriday.Run([]byte(character.Backstory)))

	page := Page{
		Character:     character,
		BackstoryHTML: backstoryHTML,
		FilePath:      filePath,
		FileName:      fileName,
	}

	newFile, err := os.Create(htmlFileName)
	if err != nil {
		logError(filePath, err)
		return 0, err
	}

	err = t.Execute(newFile, page)
	if err != nil {
		logError(filePath, err)
		newFile.Close()
		return 0, err
	}

	newFile.Close()
	clickableInput := createHyperlink("file://"+filePath, filePath)
	clickableOutput := createHyperlink("file://"+htmlFileName, htmlFileName)
	fmt.Printf("%s%s %s -> %s%s\n", Green, "✅", clickableInput, clickableOutput, Reset)
	return fileSize, nil
}

type ConversionResult struct {
	Converted int
	Failed    int
	TotalSize int64
}

func convertDirectory(directory string, t *template.Template) ConversionResult {
	files, err := ioutil.ReadDir(directory)
	if err != nil {
		panic(err)
	}
	
	result := ConversionResult{}
	for _, file := range files {
		if file.IsDir() {
			subResult := convertDirectory(filepath.Join(directory, file.Name()), t)
			result.Converted += subResult.Converted
			result.Failed += subResult.Failed
			result.TotalSize += subResult.TotalSize
		} else {
			if strings.HasSuffix(file.Name(), ".json") {
				fileSize, err := convertJSONToHtml(filepath.Join(directory, file.Name()), t)
				if err == nil {
					result.Converted++
					result.TotalSize += fileSize
				} else {
					result.Failed++
				}
			}
		}
	}
	return result
}

func main() {
	filePath := flag.String("file", "", "The path to the JSON character sheet file to be converted to an HTML page.")
	directory := flag.String("dir", "", "The directory to search for JSON character sheet files.")
	flag.Parse()

	t := template.Must(template.New("template.tmpl").ParseFiles("template.tmpl"))

	if *filePath != "" {
		if strings.HasSuffix(*filePath, ".json") {
			fileSize, err := convertJSONToHtml(*filePath, t)
			if err == nil {
				fmt.Printf("%s%s Converted 1 file (%d bytes)%s\n", Green, "📊", fileSize, Reset)
			} else {
				fmt.Printf("%s%s Failed to convert 1 file%s\n", Red, "📊", Reset)
			}
		} else {
			panic("File is not a JSON file")
		}
	} else if *directory != "" {
		result := convertDirectory(*directory, t)
		
		if result.Converted > 0 {
			if result.Failed > 0 {
				fmt.Printf("%s%s Converted %d file(s) (%d bytes), failed to convert %d file(s)%s\n", 
					Green, "📊", result.Converted, result.TotalSize, result.Failed, Reset)
			} else {
				fmt.Printf("%s%s Converted %d file(s) (%d bytes)%s\n", 
					Green, "📊", result.Converted, result.TotalSize, Reset)
			}
		} else if result.Failed > 0 {
			fmt.Printf("%s%s Failed to convert %d file(s)%s\n", Red, "📊", result.Failed, Reset)
		} else {
			fmt.Printf("%s%s No files converted%s\n", Red, "📊", Reset)
		}
	} else {
		panic("No file or directory provided")
	}
}