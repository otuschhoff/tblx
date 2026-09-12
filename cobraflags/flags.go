package cobraflags

import (
	"github.com/otuschhoff/tabular"
	"github.com/spf13/cobra"
)

const (
	SortFlagName         = "sort"
	SortFlagShorthand    = "S"
	HideColumnFlagName   = "hide-col"
	OrderColumnFlagName  = "order-col"
	SortFlagUsage        = "Sort rows by column names: col[:asc|:desc][,col2...] (default: desc for numeric columns, asc for text)"
	HideColumnFlagUsage  = "Hide a column by name; repeatable and comma-separated"
	OrderColumnFlagUsage = "Move columns to the front in this order: col1[,col2...]; the rest keep their default order"
)

func AddExportFlags(cmd *cobra.Command, options *tabular.ExportOptions) {
	for _, format := range tabular.ExportFormats {
		name := format.FlagName()
		if cmd.Flags().Lookup(name) != nil {
			continue
		}
		cmd.Flags().StringVar(exportTarget(options, format), name, "", format.Usage())
		cmd.Flags().Lookup(name).NoOptDefVal = "auto"
	}
}
func exportTarget(options *tabular.ExportOptions, format tabular.ExportFormat) *string {
	switch format {
	case tabular.ExportCSV:
		return &options.CSV
	case tabular.ExportJSON:
		return &options.JSON
	case tabular.ExportJSONL:
		return &options.JSONL
	case tabular.ExportHTML:
		return &options.HTML
	case tabular.ExportXLSX:
		return &options.XLSX
	default:
		panic("unsupported export format: " + format)
	}
}
func AddViewFlags(cmd *cobra.Command, options *tabular.ViewOptions) {
	if cmd.Flags().Lookup(SortFlagName) == nil {
		shorthand := SortFlagShorthand
		if cmd.Flags().ShorthandLookup(shorthand) != nil {
			shorthand = ""
		}
		cmd.Flags().StringSliceVarP(&options.Sort, SortFlagName, shorthand, nil, SortFlagUsage)
	}
	if cmd.Flags().Lookup(HideColumnFlagName) == nil {
		cmd.Flags().StringSliceVar(&options.HideCols, HideColumnFlagName, nil, HideColumnFlagUsage)
	}
	if cmd.Flags().Lookup(OrderColumnFlagName) == nil {
		cmd.Flags().StringSliceVar(&options.OrderCols, OrderColumnFlagName, nil, OrderColumnFlagUsage)
	}
}
