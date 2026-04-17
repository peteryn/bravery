package main

import (
	"log"
	"os"
	"strings"

	"github.com/xuri/excelize/v2"
)

func main() {
	fileName := "input.xlsx"

	f, err := excelize.OpenFile(fileName)
	if err != nil {
		log.Fatal("File does not exist")
	}
	sheetList := f.GetSheetList()
	if len(sheetList) == 0 {
		log.Fatal("File does not have any sheets")
	}


	templateStart := "<!doctype html> <html lang='en'> <head> <meta charset='UTF-8' /> <meta name='viewport' content='width=device-width, initial-scale=1.0' /> <title>Document</title> <style> *, *::before, *::after { box-sizing: border-box; margin: 0; padding: 0; } #page { width: 8.5in; height: 11in; display: grid; grid-template-columns: 1fr 1fr 1fr; grid-template-rows: repeat(10, 1fr); grid-auto-flow: column; align-items: center; font-family: Arial, Helvetica, sans-serif; font-size: 13pt; padding: 0.5in 0; } #page > div { padding-left: 0.3in; padding-top: 0.1in; padding-bottom: 0.1in; } ul, ol { list-style: none; } </style> </head> <body> <div id='page'>"
	templateEnd := "</div> </body> </html>"

	var sb strings.Builder
	sb.WriteString(templateStart)

	rows, err := f.GetRows(sheetList[0])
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

	sb.WriteString(templateEnd)
	s := sb.String()

	os.WriteFile("test.html", []byte(s), 0644)
}
