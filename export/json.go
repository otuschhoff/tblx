package export

import (
	"bufio"
	"bytes"
	"cmp"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/otuschhoff/tblx/internal/tabledata"
)

const jsonTableKey = "_table"

type jsonField struct {
	index int
	key   string
	raw   []byte
}

func exportLabel(data Data, index int) string {
	if label := strings.TrimSpace(firstTitleLine(data.Title)); label != "" {
		return label
	}
	return fmt.Sprintf("table %d", index+1)
}

func prepareJSONFields(keys []string, includeTable bool) ([]jsonField, error) {
	byKey := make(map[string]int, len(keys)+1)
	if includeTable {
		byKey[jsonTableKey] = -1
	}
	for index, key := range keys {
		byKey[key] = index
	}
	fields := make([]jsonField, 0, len(byKey))
	for key, index := range byKey {
		raw, err := json.Marshal(key)
		if err != nil {
			return nil, err
		}
		fields = append(fields, jsonField{index: index, key: key, raw: raw})
	}
	slices.SortFunc(fields, func(left, right jsonField) int {
		return cmp.Compare(left.key, right.key)
	})
	return fields, nil
}

func writeJSONString(writer *bufio.Writer, scratch *bytes.Buffer, encoder *json.Encoder, value string) error {
	if isPlainJSONASCII(value) {
		if err := writer.WriteByte('"'); err != nil {
			return err
		}
		if _, err := writer.WriteString(value); err != nil {
			return err
		}
		return writer.WriteByte('"')
	}
	scratch.Reset()
	if err := encoder.Encode(value); err != nil {
		return err
	}
	_, err := writer.Write(scratch.Bytes()[:scratch.Len()-1])
	return err
}

func isPlainJSONASCII(value string) bool {
	for index := range len(value) {
		ch := value[index]
		if ch < ' ' || ch >= 0x7f {
			return false
		}
		switch ch {
		case '"', '\\', '<', '>', '&':
			return false
		}
	}
	return true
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
	grouped, labels := groupJSONTables(tables)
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
		if _, err := writer.WriteString("\n  "); err != nil {
			return err
		}
		if _, err := writer.Write(key); err != nil {
			return err
		}
		if _, err := writer.WriteString(": "); err != nil {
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

func groupJSONTables(tables []Data) (map[string]int, []string) {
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
	return grouped, labels
}

func writeJSONArray(writer *bufio.Writer, data Data, indent string) error {
	if len(data.Rows) == 0 {
		_, err := writer.WriteString("[]")
		return err
	}
	fields, err := prepareJSONFields(data.Keys, false)
	if err != nil {
		return err
	}
	if err := writer.WriteByte('['); err != nil {
		return err
	}
	var scratch bytes.Buffer
	encoder := json.NewEncoder(&scratch)
	rowIndent := indent + "  "
	rowPrefix := "\n" + rowIndent
	fieldPrefix := "\n" + rowIndent + "  "
	rowSuffix := "\n" + rowIndent + "}"
	for index, row := range data.Rows {
		if index > 0 {
			if err := writer.WriteByte(','); err != nil {
				return err
			}
		}
		if _, err := writer.WriteString(rowPrefix); err != nil {
			return err
		}
		if err := writeJSONIndentedObject(writer, &scratch, encoder, fields, row, fieldPrefix, rowSuffix); err != nil {
			return err
		}
	}
	_, err = writer.WriteString("\n" + indent + "]")
	return err
}

func writeJSONIndentedObject(writer *bufio.Writer, scratch *bytes.Buffer, encoder *json.Encoder, fields []jsonField, row []string, fieldPrefix, rowSuffix string) error {
	if len(fields) == 0 {
		_, err := writer.WriteString("{}")
		return err
	}
	if err := writer.WriteByte('{'); err != nil {
		return err
	}
	for fieldIndex, field := range fields {
		if fieldIndex > 0 {
			if err := writer.WriteByte(','); err != nil {
				return err
			}
		}
		if _, err := writer.WriteString(fieldPrefix); err != nil {
			return err
		}
		if _, err := writer.Write(field.raw); err != nil {
			return err
		}
		if _, err := writer.WriteString(": "); err != nil {
			return err
		}
		if err := writeJSONString(writer, scratch, encoder, cell(row, field.index)); err != nil {
			return err
		}
	}
	_, err := writer.WriteString(rowSuffix)
	return err
}

func writeJSONL(path string, tables []Data) error {
	err := writeBufferedExport(path, func(writer *bufio.Writer) error {
		var scratch bytes.Buffer
		encoder := json.NewEncoder(&scratch)
		includeTable := len(tables) > 1
		for index, data := range tables {
			keys := data.Keys
			label := ""
			if includeTable {
				keys = tabledata.Keys(data.Headers, data.Columns, jsonTableKey)
				label = exportLabel(data, index)
			}
			fields, err := prepareJSONFields(keys, includeTable)
			if err != nil {
				return err
			}
			for _, row := range data.Rows {
				if err := writeJSONLRow(writer, &scratch, encoder, fields, row, label); err != nil {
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

func writeJSONLRow(writer *bufio.Writer, scratch *bytes.Buffer, encoder *json.Encoder, fields []jsonField, row []string, tableLabel string) error {
	if err := writer.WriteByte('{'); err != nil {
		return err
	}
	for fieldIndex, field := range fields {
		if fieldIndex > 0 {
			if err := writer.WriteByte(','); err != nil {
				return err
			}
		}
		if _, err := writer.Write(field.raw); err != nil {
			return err
		}
		if err := writer.WriteByte(':'); err != nil {
			return err
		}
		value := tableLabel
		if field.index >= 0 {
			value = cell(row, field.index)
		}
		if err := writeJSONString(writer, scratch, encoder, value); err != nil {
			return err
		}
	}
	_, err := writer.WriteString("}\n")
	return err
}
