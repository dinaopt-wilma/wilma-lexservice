package util

import (
	"fmt"
	"log"
	"strings"

	excelize "github.com/xuri/excelize/v2"
)

type DefinitionReader struct {
	definitions map[string]string
}

func NewDefinitionReader() *DefinitionReader {
	dr := DefinitionReader{}
	dr.definitions = make(map[string]string)
	_ = dr.ReadExcelDefinitions("files/definitions.xlsx")

	return &dr
}

// ReadExcelDefinitions reads definitions from an Excel file with multiple sheets
// Each sheet should have 3 columns: topic, subtopic, definition
func (dr *DefinitionReader) ReadExcelDefinitions(filePath string) error {
	log.Printf("custom: Reading definitions from %s", filePath)

	f, err := excelize.OpenFile(filePath)
	if err != nil {
		return fmt.Errorf("failed to open Excel file: %w", err)
	}
	defer f.Close()

	sheetNames := f.GetSheetList()

	for _, sheetName := range sheetNames {
		log.Printf("custom: Processing sheet %s", sheetName)

		rows, err := f.GetRows(sheetName)
		if err != nil {
			return fmt.Errorf("custom: failed to get rows from sheet %s: %w", sheetName, err)
		}

		// Process each row
		for i := 1; i < len(rows); i++ {
			row := rows[i]

			if len(row) < 3 {
				continue
			}

			topic := strings.TrimSpace(row[0])
			subtopic := strings.TrimSpace(row[1])
			definition := strings.TrimSpace(row[2])

			// Skip rows without a definition
			if definition == "" {
				continue
			}

			// Determine the key (use the most specific non-empty value)
			var key string
			if subtopic != "" {
				key = subtopic
			} else if topic != "" {
				key = topic
			}

			key = strings.ReplaceAll(key, "\n", "")
			key = strings.ReplaceAll(key, "\r", "")
			key = strings.ReplaceAll(key, "\t", "")

			if key == "" {
				continue
			}

			dr.definitions[key] = definition
		}
	}

	return nil
}

// GetDefinition returns the definition for a given key
func (dr *DefinitionReader) GetDefinition(key string) (string, bool) {
	definition, exists := dr.definitions[key]
	return definition, exists
}

// GetAllWords returns all definition keys
func (dr *DefinitionReader) GetAllWords() []string {
	keys := make([]string, 0, len(dr.definitions))
	for key := range dr.definitions {
		keys = append(keys, key)
	}
	return keys
}
