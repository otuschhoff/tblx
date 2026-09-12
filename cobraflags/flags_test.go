package cobraflags

import (
	"github.com/otuschhoff/tabular"
	"github.com/spf13/cobra"
	"testing"
)

func TestAddExportFlagsPreservesBespokeFormats(t *testing.T) {
	cmd := &cobra.Command{Use: "demo"}
	var bespoke string
	cmd.Flags().StringVar(&bespoke, tabular.ExportXLSX.FlagName(), "", "bespoke")
	options := tabular.ExportOptions{}
	AddExportFlags(cmd, &options)
	if cmd.Flags().Lookup(tabular.ExportXLSX.FlagName()).Usage != "bespoke" || cmd.Flags().Lookup(tabular.ExportCSV.FlagName()).NoOptDefVal != "auto" {
		t.Fatal("export flags were not registered compatibly")
	}
}
func TestAddViewFlagsRegistersAndRespectsExistingFlags(t *testing.T) {
	cmd := &cobra.Command{Use: "demo"}
	var state []string
	cmd.Flags().StringArrayVarP(&state, "state", "S", nil, "state")
	options := tabular.ViewOptions{}
	AddViewFlags(cmd, &options)
	if flag := cmd.Flags().Lookup(SortFlagName); flag == nil || flag.Shorthand != "" {
		t.Fatalf("sort flag = %+v", flag)
	}
	if cmd.Flags().Lookup(HideColumnFlagName) == nil || cmd.Flags().Lookup(OrderColumnFlagName) == nil {
		t.Fatal("missing view flags")
	}
}
