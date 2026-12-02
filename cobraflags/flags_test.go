package cobraflags

import (
	"testing"

	"github.com/spf13/cobra"

	"github.com/otuschhoff/tblx"
	"github.com/otuschhoff/tblx/export"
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

func TestAddExportFlagsIgnoresUnsupportedFormats(t *testing.T) {
	previous := export.Formats
	t.Cleanup(func() { export.Formats = previous })
	unknown := export.Format("unknown")
	export.Formats = []export.Format{unknown, export.JSON}
	cmd := &cobra.Command{Use: "demo"}
	var options export.Options
	AddExportFlags(cmd, &options)
	if cmd.Flags().Lookup(unknown.FlagName()) != nil {
		t.Fatal("registered unsupported export flag")
	}
	if err := cmd.ParseFlags([]string{"--output-json"}); err != nil {
		t.Fatal(err)
	}
	if options.JSON != "auto" || cmd.Flags().Lookup(export.CSV.FlagName()) != nil {
		t.Fatalf("JSON option = %q; omitted CSV flag was registered: %v", options.JSON, cmd.Flags().Lookup(export.CSV.FlagName()) != nil)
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
