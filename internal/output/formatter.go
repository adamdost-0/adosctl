package output

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/olekukonko/tablewriter"
	"github.com/spf13/viper"
	"gopkg.in/yaml.v3"
)

// Formatter handles output rendering in the configured format.
type Formatter struct {
	format string
	writer io.Writer
}

// New creates a Formatter using the configured output format.
func New() *Formatter {
	format := viper.GetString("output")
	if format == "" {
		format = "table"
	}
	return &Formatter{
		format: strings.ToLower(format),
		writer: os.Stdout,
	}
}

// Render outputs data in the configured format.
// For table output, headers and rows are required.
// For json/yaml, data should be the structured object.
func (f *Formatter) Render(data interface{}, headers []string, rows [][]string) error {
	switch f.format {
	case "json":
		return f.renderJSON(data)
	case "yaml":
		return f.renderYAML(data)
	case "csv":
		return f.renderCSV(headers, rows)
	default:
		return f.renderTable(headers, rows)
	}
}

func (f *Formatter) renderJSON(data interface{}) error {
	enc := json.NewEncoder(f.writer)
	enc.SetIndent("", "  ")
	return enc.Encode(data)
}

func (f *Formatter) renderYAML(data interface{}) error {
	enc := yaml.NewEncoder(f.writer)
	enc.SetIndent(2)
	defer enc.Close()
	return enc.Encode(data)
}

func (f *Formatter) renderCSV(headers []string, rows [][]string) error {
	w := csv.NewWriter(f.writer)
	defer w.Flush()
	if err := w.Write(headers); err != nil {
		return err
	}
	for _, row := range rows {
		if err := w.Write(row); err != nil {
			return err
		}
	}
	return nil
}

func (f *Formatter) renderTable(headers []string, rows [][]string) error {
	if len(rows) == 0 {
		fmt.Fprintln(f.writer, "No results found.")
		return nil
	}

	table := tablewriter.NewWriter(f.writer)
	table.SetHeader(headers)
	table.SetBorder(false)
	table.SetHeaderAlignment(tablewriter.ALIGN_LEFT)
	table.SetAlignment(tablewriter.ALIGN_LEFT)
	table.SetCenterSeparator("")
	table.SetColumnSeparator("")
	table.SetRowSeparator("")
	table.SetHeaderLine(false)
	table.SetTablePadding("  ")
	table.SetNoWhiteSpace(true)
	table.AppendBulk(rows)
	table.Render()
	return nil
}
