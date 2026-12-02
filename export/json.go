package export

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/otuschhoff/tblx/internal/tabledata"
)

func exportLabel(data Data, index int) string {
	if label := strings.TrimSpace(firstTitleLine(data.Title)); label != "" {
		return label
	}
	return fmt.Sprintf("table %d", index+1)
}

func fillJSONObject(object map[string]string, keys, row []string) {
	for index, key := range keys {
		object[key] = cell(row, index)
	}
}

func writeJSON(path string, tables []Data) error {
	if err := writeBufferedExport(path, func(writer *bufio.Writer) error {
		return writeJSONDocument(writer, tables)
	}); err != nil {
		return fmt.Errorf("write JSON export %q: %w", path, err)
	}
	return nil
}

func writeJSONDocument(writer *bufio.Writer, tables []Data) error {
	if len(tables) == 1 {
		if err := writeJSONArray(writer, tables[0], ""); err != nil {
			return err
		}
		return writer.WriteByte('\n')
	}
	grouped := make(map[string]int, len(tables))
	labels := make([]string, 0, len(tables))
	for index, data := range tables {
		label := exportLabel(data, index)
		if _, exists := grouped[label]; !exists {
			labels = append(labels, label)
		}
		grouped[label] = index
	}
	slices.Sort(labels)
	if err := writer.WriteByte('{'); err != nil {
		return err
	}
	for index, label := range labels {
		if index > 0 {
			if err := writer.WriteByte(','); err != nil {
				return err
			}
		}
		key, err := json.Marshal(label)
		if err != nil {
			return err
		}
		if _, err := fmt.Fprintf(writer, "\n  %s: ", key); err != nil {
			return err
		}
		if err := writeJSONArray(writer, tables[grouped[label]], "  "); err != nil {
			return err
		}
	}
	if len(labels) > 0 {
		if err := writer.WriteByte('\n'); err != nil {
			return err
		}
	}
	_, err := writer.WriteString("}\n")
	return err
}

func writeJSONArray(writer *bufio.Writer, data Data, indent string) error {
	if len(data.Rows) == 0 {
		_, err := writer.WriteString("[]")
		return err
	}
	if err := writer.WriteByte('['); err != nil {
		return err
	}
	var encoded bytes.Buffer
	encoder := json.NewEncoder(&encoded)
	rowIndent := indent + "  "
	encoder.SetIndent(rowIndent, "  ")
	object := make(map[string]string, len(data.Keys))
	for index, row := range data.Rows {
		if index > 0 {
			if err := writer.WriteByte(','); err != nil {
				return err
			}
		}
		if _, err := writer.WriteString("\n" + rowIndent); err != nil {
			return err
		}
		fillJSONObject(object, data.Keys, row)
		encoded.Reset()
		if err := encoder.Encode(object); err != nil {
			return err
		}
		if _, err := writer.Write(encoded.Bytes()[:encoded.Len()-1]); err != nil {
			return err
		}
	}
	_, err := writer.WriteString("\n" + indent + "]")
	return err
}

func writeJSONL(path string, tables []Data) error {
	err := writeBufferedExport(path, func(writer *bufio.Writer) error {
		encoder := json.NewEncoder(writer)
		const tableKey = "_table"
		for index, data := range tables {
			object := make(map[string]string, len(data.Keys)+1)
			if len(tables) > 1 {
				data.Keys = tabledata.Keys(data.Headers, data.Columns, tableKey)
				object[tableKey] = exportLabel(data, index)
			}
			for _, row := range data.Rows {
				fillJSONObject(object, data.Keys, row)
				if err := encoder.Encode(object); err != nil {
					return err
				}
			}
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("write JSONL export %q: %w", path, err)
	}
	return nil
}
