package excel

import (
	"fmt"
	"net/http"
	"net/url"

	"github.com/xuri/excelize/v2"
)

// ExportExcel generates an Excel file and writes it to the http.ResponseWriter.
// w: http.ResponseWriter to write the file to.
// filename: the name of the file (e.g., "users.xlsx").
// sheetName: the name of the sheet.
// headers: the header row.
// data: the data rows.
func ExportExcel(w http.ResponseWriter, filename string, sheetName string, headers []string, data [][]any) error {
	f := excelize.NewFile()
	defer func() {
		if err := f.Close(); err != nil {
			fmt.Printf("failed to close excel file: %v\n", err)
		}
	}()

	// Create a new sheet.
	index, err := f.NewSheet(sheetName)
	if err != nil {
		return err
	}

	// Set value of a cell.
	for i, header := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue(sheetName, cell, header)
	}

	for i, row := range data {
		for j, col := range row {
			cell, _ := excelize.CoordinatesToCellName(j+1, i+2)
			f.SetCellValue(sheetName, cell, col)
		}
	}

	// Set active sheet of the workbook.
	f.SetActiveSheet(index)

	// Delete Default Sheet1 if it's not our sheetName
	if sheetName != "Sheet1" {
		f.DeleteSheet("Sheet1")
	}

	// Set headers for file download.
	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%s", url.QueryEscape(filename)))
	w.Header().Set("Access-Control-Expose-Headers", "Content-Disposition")

	// Write the file to the response writer.
	if err := f.Write(w); err != nil {
		return err
	}

	return nil
}
