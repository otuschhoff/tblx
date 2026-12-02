// Package cobraflags binds table view and export options to Cobra commands.
package cobraflags

import (
	"github.com/spf13/cobra"

	"github.com/otuschhoff/tblx"
	"github.com/otuschhoff/tblx/export"
	"github.com/otuschhoff/tblx/internal/tablecmd"
)

// Names, shorthand, and help text for view flags.
const (
	SortFlagName         = tablecmd.Sort
	SortFlagShorthand    = "S"
	HideColumnFlagName   = tablecmd.HideColumn
	OrderColumnFlagName  = tablecmd.OrderColumn
	SortFlagUsage        = "Sort rows by column names: col[:asc|:desc][,col2...] (default: desc for numeric columns, asc for text)"
	HideColumnFlagUsage  = "Hide a column by name; repeatable and comma-separated"
	OrderColumnFlagUsage = "Move columns to the front in this order: col1[,col2...]; the rest keep their default order"
)

// AddExportFlags binds supported export flags to options without replacing existing flags.
// A flag supplied without a path selects automatic naming.
func AddExportFlags(cmd *cobra.Command, options *export.Options) {
	for _, format := range export.Formats {
		name := format.FlagName()
		if cmd.Flags().Lookup(name) != nil {
			continue
		}
		target := exportTarget(options, format)
		if target == nil {
			continue
		}
		cmd.Flags().StringVar(target, name, "", format.Usage())
		cmd.Flags().Lookup(name).NoOptDefVal = tablecmd.AutomaticPath
	}
}

func exportTarget(options *export.Options, format export.Format) *string {
	switch format {
	case export.CSV:
		return &options.CSV
	case export.JSON:
		return &options.JSON
	case export.JSONL:
		return &options.JSONL
	case export.HTML:
		return &options.HTML
	case export.XLSX:
		return &options.XLSX
	default:
		return nil
	}
}

// AddViewFlags binds view flags to options without replacing existing flags or shorthands.
func AddViewFlags(cmd *cobra.Command, options *tblx.ViewOptions) {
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
