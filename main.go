package main

import (
	"html/template"
	"log"
	"os"
	"strings"

	"github.com/xuri/excelize/v2"
)

type Data struct {
	Values template.HTML
}

func main() {
	fileName := "input.xlsx"

	f, err := excelize.OpenFile(fileName)
	if err != nil {
		log.Fatal("File does not exist")
	}

	html := ProcessSpreadsheet(f)

	file, err := os.Create("output.html")
	if err != nil {
		log.Fatal("Failed to create file")
	}

	var outputData Data
	outputData.Values = html
	t, err := template.ParseFiles("index.html")
	err = t.Execute(file, outputData)
}

func ProcessSpreadsheet(f *excelize.File) template.HTML {
	var sb strings.Builder
	sheetList := f.GetSheetList()
	if len(sheetList) == 0 {
		log.Fatal("File does not have any sheets")
	}
	rows, err := f.GetRows(sheetList[0])
	if err != nil {
		log.Fatal()
	}
	for _, row := range rows {
		line1 := row[0]
		address := strings.Split(row[1], " ")
		addressLen := len(address)
		firstHalf := address[:addressLen-3]
		secondHalf := address[addressLen-3:]
		line2 := strings.Join(firstHalf, " ")
		line3 := strings.Join(secondHalf, " ")

		lines := [3]string{line1, line2, line3}
		sb.WriteString("<div><ul>")
		for _, line := range lines {
			sb.WriteString("<li>")
			sb.WriteString(line)
			sb.WriteString("<li>")
		}
		sb.WriteString("</ul></div>")
	}
	s := sb.String()
	return template.HTML(s)
}
