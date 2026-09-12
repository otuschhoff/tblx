package cobraflags

import (
	"github.com/otuschhoff/tblx"
	"github.com/otuschhoff/tblx/export"
	"github.com/spf13/cobra"
	"testing"
)

func TestAddExportFlagsPreservesBespokeFormats(t *testing.T) {
	cmd := &cobra.Command{Use: "demo"}
	var bespoke string
	cmd.Flags().StringVar(&bespoke, export.XLSX.FlagName(), "", "bespoke")
	options := export.Options{}
	AddExportFlags(cmd, &options)
	if cmd.Flags().Lookup(export.XLSX.FlagName()).Usage != "bespoke" || cmd.Flags().Lookup(export.CSV.FlagName()).NoOptDefVal != "auto" {
		t.Fatal("export flags were not registered compatibly")
	}
}
func TestAddViewFlagsRegistersAndRespectsExistingFlags(t *testing.T) {
	cmd := &cobra.Command{Use: "demo"}
	var state []string
	cmd.Flags().StringArrayVarP(&state, "state", "S", nil, "state")
	options := tblx.ViewOptions{}
	AddViewFlags(cmd, &options)
	if flag := cmd.Flags().Lookup(SortFlagName); flag == nil || flag.Shorthand != "" {
		t.Fatalf("sort flag = %+v", flag)
	}
	if cmd.Flags().Lookup(HideColumnFlagName) == nil || cmd.Flags().Lookup(OrderColumnFlagName) == nil {
		t.Fatal("missing view flags")
	}
}
