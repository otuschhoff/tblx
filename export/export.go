// Package export writes tables to trusted, caller-selected filesystem paths.
// Writes can overwrite files and are not atomic.
package export

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/otuschhoff/tblx"
	"github.com/otuschhoff/tblx/internal/tablecmd"
)

// Format identifies an export encoding and its corresponding CLI flag.
type Format string

const (
	defaultExportName     = "table"
	exportTimestampLayout = "2006-01-02 15-04-05"
	exportDirMode         = 0o755
	exportFileMode        = 0o644
)

// Supported export encodings.
const (
	CSV   Format = tablecmd.CSV
	JSON  Format = tablecmd.JSON
	JSONL Format = tablecmd.JSONL
	HTML  Format = tablecmd.HTML
	XLSX  Format = tablecmd.XLSX
)

// ErrUnsupportedFormat indicates that an export format is not supported.
var ErrUnsupportedFormat = errors.New("unsupported table export format")

// Formats controls the order of supported formats for exports and export flags.
// Unsupported entries are ignored. Do not modify Formats during concurrent use.
var Formats = []Format{CSV, JSON, JSONL, HTML, XLSX}

// FlagName returns the long option name without leading dashes.
func (format Format) FlagName() string { return "output-" + string(format) }

// Usage returns the CLI description, using generic text for unknown formats.
func (format Format) Usage() string {
	switch format {
	case CSV:
		return "Write a CSV export, optionally to the specified path"
	case JSON:
		return "Write a JSON export, optionally to the specified path"
	case JSONL:
		return "Write a JSON Lines export, optionally to the specified path"
	case HTML:
		return "Write a styled standalone HTML export, optionally to the specified path"
	case XLSX:
		return "Write an XLSX export, optionally to the specified path"
	default:
		return "Write an export, optionally to the specified path"
	}
}

// Options selects export destinations. Blank fields disable their format, so the
// zero value requests no writes. "auto" derives a filename from BaseName and the time.
// NeutralizeCSVFormulas prefixes formula-like CSV headers and cells with a leading apostrophe.
// A non-nil HTMLTheme must contain trusted CSS values.
type Options struct {
	BaseName              string
	CSV                   string
	JSON                  string
	JSONL                 string
	HTML                  string
	XLSX                  string
	NeutralizeCSVFormulas bool
	HTMLTheme             *HTMLTheme
}

// Requested returns enabled, supported formats in Formats order, or nil if none are enabled.
func (options Options) Requested() []Format {
	requests := requestedExports(options)
	if len(requests) == 0 {
		return nil
	}
	formats := make([]Format, 0, len(requests))
	for _, request := range requests {
		formats = append(formats, request.format)
	}
	return formats
}

// Write exports one table and announces successful writes to stdout.
func Write(model tblx.Table, options Options) error {
	return WriteWithAnnouncements(model, options, os.Stdout)
}

// WriteQuiet exports one table without announcements.
func WriteQuiet(model tblx.Table, options Options) error {
	return WriteWithAnnouncements(model, options, nil)
}

// WriteAll exports tables in input order and announces successful writes to stdout.
// The first error stops further exports without undoing files already written.
func WriteAll(models []tblx.Table, options Options) error {
	return writeTableModels(models, options, os.Stdout)
}

// WriteWithAnnouncements writes exports and reports successful paths to announcements.
// A nil writer suppresses announcements. A write error stops subsequent exports;
// files already written remain in place.
func WriteWithAnnouncements(model tblx.Table, options Options, announcements io.Writer) error {
	return writeTableModels([]tblx.Table{model}, options, announcements)
}

// ResolvePath returns a trimmed explicit path or a timestamped default for blank or "auto".
// It does not validate the path or create files.
func ResolvePath(value, name string, format Format) string {
	value = strings.TrimSpace(value)
	if value != "" && value != tablecmd.AutomaticPath {
		return value
	}
	base := strings.TrimSpace(name)
	if base == "" {
		base = defaultExportName
	}
	return fmt.Sprintf("%s %s.%s", base, time.Now().Format(exportTimestampLayout), format)
}

type exportRequest struct {
	format Format
	path   string
}

func requestedExports(options Options) []exportRequest {
	var requests []exportRequest
	for _, format := range Formats {
		if path := target(&options, format); path != nil && strings.TrimSpace(*path) != "" {
			requests = append(requests, exportRequest{format: format, path: *path})
		}
	}
	return requests
}

func target(options *Options, format Format) *string {
	return tablecmd.FormatTarget(string(format), &options.CSV, &options.JSON, &options.JSONL, &options.HTML, &options.XLSX)
}

func effectiveBaseName(options Options, models []tblx.Table) string {
	if strings.TrimSpace(options.BaseName) != "" {
		return options.BaseName
	}
	if len(models) == 1 {
		return models[0].Export.BaseName
	}
	return ""
}

func writeTableModels(models []tblx.Table, options Options, announcements io.Writer) error {
	requests := requestedExports(options)
	if len(requests) == 0 || len(models) == 0 {
		return nil
	}
	baseName := effectiveBaseName(options, models)
	tables := make([]Data, 0, len(models))
	styled := slices.ContainsFunc(requests, func(request exportRequest) bool { return request.format == HTML })
	rows := 0
	for _, model := range models {
		data := dataFor(model, styled)
		tables = append(tables, data)
		rows += len(data.Rows)
	}
	for _, request := range requests {
		path := ResolvePath(request.path, baseName, request.format)
		written, err := writeExport(path, request.format, tables, baseName, options)
		if err != nil {
			return err
		}
		if announcements != nil {
			message := fmt.Sprintf("wrote %d rows to %s\n", rows, strings.Join(written, ", "))
			count, err := io.WriteString(announcements, message)
			if err != nil {
				return fmt.Errorf("write export announcement: %w", err)
			}
			if count != len(message) {
				return fmt.Errorf("write export announcement: %w", io.ErrShortWrite)
			}
		}
	}
	return nil
}

func writeExport(path string, format Format, tables []Data, baseName string, options Options) ([]string, error) {
	if directory := filepath.Dir(path); directory != "" && directory != "." {
		if err := os.MkdirAll(directory, exportDirMode); err != nil {
			return nil, fmt.Errorf("create export dir for %s: %w", path, err)
		}
	}
	switch format {
	case CSV:
		return writeCSV(path, tables, options.NeutralizeCSVFormulas)
	case JSON:
		return []string{path}, writeJSON(path, tables)
	case JSONL:
		return []string{path}, writeJSONL(path, tables)
	case HTML:
		return []string{path}, writeHTML(path, tables, baseName, htmlTheme(options))
	case XLSX:
		return []string{path}, writeXLSX(path, tables)
	default:
		return nil, fmt.Errorf("%w %q", ErrUnsupportedFormat, format)
	}
}

func writeBufferedExport(path string, write func(*bufio.Writer) error) error {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, exportFileMode)
	if err != nil {
		return err
	}
	return writeBufferedFile(file, write)
}

func writeBufferedFile(file io.WriteCloser, write func(*bufio.Writer) error) (err error) {
	defer closeExport(file, &err)
	buffer := bufio.NewWriter(file)
	if err := write(buffer); err != nil {
		return err
	}
	return buffer.Flush()
}

func closeExport(closer io.Closer, result *error) {
	if err := closer.Close(); err != nil {
		*result = errors.Join(*result, fmt.Errorf("close export: %w", err))
	}
}
