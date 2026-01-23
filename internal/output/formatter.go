package output

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"reflect"
	"sort"
	"strings"
	"text/tabwriter"

	"gopkg.in/yaml.v3"
)

// Format outputs data in the specified format to the writer
func Format(data interface{}, format string, w io.Writer) error {
	switch format {
	case "json":
		return FormatJSON(data, w)
	case "yaml":
		return FormatYAML(data, w)
	case "csv":
		return FormatCSV(data, w)
	case "table":
		return FormatTable(data, w)
	default:
		return fmt.Errorf("unsupported output format: %s", format)
	}
}

// FormatJSON outputs data as JSON
func FormatJSON(data interface{}, w io.Writer) error {
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	return encoder.Encode(data)
}

// FormatYAML outputs data as YAML
func FormatYAML(data interface{}, w io.Writer) error {
	encoder := yaml.NewEncoder(w)
	encoder.SetIndent(2)
	defer encoder.Close()
	return encoder.Encode(data)
}

// FormatCSV outputs data as CSV
// For complex nested structures, converts them to JSON strings
func FormatCSV(data interface{}, w io.Writer) error {
	writer := csv.NewWriter(w)
	defer writer.Flush()

	// Convert data to slice of maps if it's not already
	var rows []map[string]interface{}

	switch v := data.(type) {
	case []map[string]interface{}:
		rows = v
	case map[string]interface{}:
		rows = []map[string]interface{}{v}
	case []interface{}:
		for _, item := range v {
			if m, ok := item.(map[string]interface{}); ok {
				rows = append(rows, m)
			}
		}
	default:
		// Try to convert using reflection
		val := reflect.ValueOf(data)
		if val.Kind() == reflect.Slice {
			for i := 0; i < val.Len(); i++ {
				item := val.Index(i).Interface()
				if m, ok := item.(map[string]interface{}); ok {
					rows = append(rows, m)
				}
			}
		}
	}

	if len(rows) == 0 {
		return fmt.Errorf("cannot convert data to CSV format")
	}

	// Get all unique keys from all rows (headers)
	headerMap := make(map[string]bool)
	for _, row := range rows {
		for key := range row {
			headerMap[key] = true
		}
	}

	// Sort headers for consistent output
	headers := make([]string, 0, len(headerMap))
	for key := range headerMap {
		headers = append(headers, key)
	}
	sort.Strings(headers)

	// Write header row
	if err := writer.Write(headers); err != nil {
		return err
	}

	// Write data rows
	for _, row := range rows {
		record := make([]string, len(headers))
		for i, header := range headers {
			record[i] = formatValue(row[header])
		}
		if err := writer.Write(record); err != nil {
			return err
		}
	}

	return nil
}

// FormatTable outputs data as a formatted table
func FormatTable(data interface{}, w io.Writer) error {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	defer tw.Flush()

	// Convert data to slice of maps if it's not already
	var rows []map[string]interface{}

	switch v := data.(type) {
	case []map[string]interface{}:
		rows = v
	case map[string]interface{}:
		// For a single map, display as key-value pairs
		fmt.Fprintln(tw, "KEY\tVALUE")
		fmt.Fprintln(tw, "---\t-----")

		// Sort keys for consistent output
		keys := make([]string, 0, len(v))
		for key := range v {
			keys = append(keys, key)
		}
		sort.Strings(keys)

		for _, key := range keys {
			fmt.Fprintf(tw, "%s\t%s\n", key, formatValue(v[key]))
		}
		return nil
	case []interface{}:
		for _, item := range v {
			if m, ok := item.(map[string]interface{}); ok {
				rows = append(rows, m)
			}
		}
	default:
		// Try to convert using reflection
		val := reflect.ValueOf(data)
		if val.Kind() == reflect.Slice {
			for i := 0; i < val.Len(); i++ {
				item := val.Index(i).Interface()
				if m, ok := item.(map[string]interface{}); ok {
					rows = append(rows, m)
				}
			}
		}
	}

	if len(rows) == 0 {
		return fmt.Errorf("cannot convert data to table format")
	}

	// Get all unique keys from all rows (headers)
	headerMap := make(map[string]bool)
	for _, row := range rows {
		for key := range row {
			headerMap[key] = true
		}
	}

	// Sort headers for consistent output
	headers := make([]string, 0, len(headerMap))
	for key := range headerMap {
		headers = append(headers, key)
	}
	sort.Strings(headers)

	// Write header row (uppercase)
	headerLine := make([]string, len(headers))
	separatorLine := make([]string, len(headers))
	for i, h := range headers {
		headerLine[i] = strings.ToUpper(h)
		separatorLine[i] = strings.Repeat("-", len(h))
	}
	fmt.Fprintln(tw, strings.Join(headerLine, "\t"))
	fmt.Fprintln(tw, strings.Join(separatorLine, "\t"))

	// Write data rows
	for _, row := range rows {
		values := make([]string, len(headers))
		for i, header := range headers {
			values[i] = formatValue(row[header])
		}
		fmt.Fprintln(tw, strings.Join(values, "\t"))
	}

	return nil
}

// formatValue converts a value to a string representation
// Complex types (maps, slices) are converted to JSON strings
func formatValue(v interface{}) string {
	if v == nil {
		return ""
	}

	switch val := v.(type) {
	case string:
		return val
	case int, int8, int16, int32, int64:
		return fmt.Sprintf("%d", val)
	case uint, uint8, uint16, uint32, uint64:
		return fmt.Sprintf("%d", val)
	case float32, float64:
		return fmt.Sprintf("%v", val)
	case bool:
		return fmt.Sprintf("%t", val)
	default:
		// For complex types, convert to JSON string
		jsonBytes, err := json.Marshal(v)
		if err != nil {
			return fmt.Sprintf("%v", v)
		}
		return string(jsonBytes)
	}
}
