package export

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

var csvFilenameReplacer = strings.NewReplacer(`"`, " ", "<", " ", ">", " ", "|", " ")

func csvPath(path string, data Data, index, total int) string {
	if total <= 1 {
		return path
	}
	directory := strings.TrimSuffix(path, filepath.Ext(path))
	source := data.Title
	if strings.TrimSpace(data.SheetName) != "" {
		source = data.SheetName
	}
	label := strings.TrimSpace(csvFilenameReplacer.Replace(SheetName(source)))
	if label == "" || label == defaultSheetName {
		label = fmt.Sprintf("table %d", index+1)
	}
	return filepath.Join(directory, fmt.Sprintf("%02d %s.csv", index+1, label))
}

func writeCSV(path string, tables []Data, neutralize bool) ([]string, error) {
	var written []string
	for index, data := range tables {
		tablePath := csvPath(path, data, index, len(tables))
		if directory := filepath.Dir(tablePath); directory != "" && directory != "." {
			if err := os.MkdirAll(directory, exportDirMode); err != nil {
				return nil, fmt.Errorf("create CSV export dir %s: %w", directory, err)
			}
		}
		file, err := os.OpenFile(tablePath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, exportFileMode)
		if err != nil {
			return nil, fmt.Errorf("write CSV export %q: %w", tablePath, err)
		}
		if err := writeCSVFileWithOptions(file, data, neutralize); err != nil {
			return nil, fmt.Errorf("write CSV export %q: %w", tablePath, err)
		}
		written = append(written, tablePath)
	}
	if len(tables) > 1 && len(written) > 0 {
		return []string{filepath.Dir(written[0])}, nil
	}
	return written, nil
}

func writeCSVFile(file io.WriteCloser, data Data) error {
	return writeCSVFileWithOptions(file, data, false)
}

func writeCSVFileWithOptions(file io.WriteCloser, data Data, neutralize bool) (err error) {
	defer closeExport(file, &err)
	writer := csv.NewWriter(file)
	record := make([]string, len(data.Headers))
	if len(data.Headers) > 0 {
		for index, header := range data.Headers {
			record[index] = formatCSVField(header, neutralize)
		}
		if err := writer.Write(record); err != nil {
			return err
		}
	}
	for _, row := range data.Rows {
		for index := range record {
			record[index] = formatCSVField(cell(row, index), neutralize)
		}
		if err := writer.Write(record); err != nil {
			return err
		}
	}
	writer.Flush()
	return writer.Error()
}

func formatCSVField(value string, neutralize bool) string {
	if neutralize && needsCSVQuote(value) {
		return "'" + value
	}
	return value
}
