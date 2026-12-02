package export

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/otuschhoff/tblx/internal/tabledata"
)

func exportLabel(data Data, index int) string {
	if label := strings.TrimSpace(firstTitleLine(data.Title)); label != "" {
		return label
	}
	return fmt.Sprintf("table %d", index+1)
}

func objects(data Data) []map[string]string {
	values := make([]map[string]string, 0, len(data.Rows))
	for _, row := range data.Rows {
		object := make(map[string]string, len(data.Keys))
		for index, key := range data.Keys {
			object[key] = cell(row, index)
		}
		values = append(values, object)
	}
	return values
}

func writeJSON(path string, tables []Data) error {
	var payload any
	if len(tables) == 1 {
		payload = objects(tables[0])
	} else {
		grouped := make(map[string][]map[string]string, len(tables))
		for index, data := range tables {
			grouped[exportLabel(data, index)] = objects(data)
		}
		payload = grouped
	}
	encoded, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal JSON export: %w", err)
	}
	if err := os.WriteFile(path, append(encoded, '\n'), exportFileMode); err != nil {
		return fmt.Errorf("write JSON export %q: %w", path, err)
	}
	return nil
}

func writeJSONL(path string, tables []Data) error {
	var document strings.Builder
	const tableKey = "_table"
	for index, data := range tables {
		label := exportLabel(data, index)
		if len(tables) > 1 {
			data.Keys = tabledata.Keys(data.Headers, data.Columns, tableKey)
		}
		for _, object := range objects(data) {
			if len(tables) > 1 {
				object[tableKey] = label
			}
			encoded, err := json.Marshal(object)
			if err != nil {
				return fmt.Errorf("marshal JSONL export: %w", err)
			}
			document.Write(encoded)
			document.WriteByte('\n')
		}
	}
	if err := os.WriteFile(path, []byte(document.String()), exportFileMode); err != nil {
		return fmt.Errorf("write JSONL export %q: %w", path, err)
	}
	return nil
}
