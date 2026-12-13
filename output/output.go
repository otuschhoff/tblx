// Package output dispatches tables to terminal or custom sinks and collects tables for export.
package output

import (
	"io"
	"os"
	"slices"
	"sync"

	"github.com/otuschhoff/tblx"
	"github.com/otuschhoff/tblx/cli"
	"github.com/otuschhoff/tblx/export"
)

// Sink implementations must synchronize their own state if called concurrently.
type Sink interface {
	Table(tblx.Table, export.Options) error
}

// StdoutSink uses Out for table text and export announcements. A nil Out selects stdout.
type StdoutSink struct{ Out io.Writer }

// Table renders the table before exporting. A render error prevents exports from starting.
func (sink StdoutSink) Table(model tblx.Table, options export.Options) error {
	writer := sink.Out
	if writer == nil {
		writer = os.Stdout
	}
	if err := cli.RenderToChecked(writer, model, cli.Options{Color: true}); err != nil {
		return err
	}
	return export.WriteWithAnnouncements(model, options, writer)
}

type sinkRegistration struct{ sink Sink }

var defaultSinkState struct {
	sync.RWMutex
	active []*sinkRegistration
}

// SetDefaultSink installs a sink until its idempotent restore function is called.
// The newest active registration wins. A nil sink temporarily selects StdoutSink.
func SetDefaultSink(sink Sink) (restore func()) {
	if sink == nil {
		sink = StdoutSink{}
	}
	registration := &sinkRegistration{sink: sink}
	defaultSinkState.Lock()
	defaultSinkState.active = append(defaultSinkState.active, registration)
	defaultSinkState.Unlock()
	return sync.OnceFunc(func() {
		defaultSinkState.Lock()
		defer defaultSinkState.Unlock()
		if index := slices.Index(defaultSinkState.active, registration); index >= 0 {
			defaultSinkState.active = slices.Delete(defaultSinkState.active, index, index+1)
		}
	})
}

func currentSink() Sink {
	defaultSinkState.RLock()
	defer defaultSinkState.RUnlock()
	if active := defaultSinkState.active; len(active) != 0 {
		return active[len(active)-1].sink
	}
	return StdoutSink{}
}

// Print sends a table to the current sink without export options, discarding its error.
func Print(model tblx.Table) { _ = currentSink().Table(model, export.Options{}) }

// PrintAndExport sends the table and export options to the current sink and returns its error.
func PrintAndExport(model tblx.Table, options export.Options) error {
	return currentSink().Table(model, options)
}

// Collector retains tables for export. Its zero value is ready to use.
// Calls on the same collector must not overlap.
type Collector struct{ tables []tblx.Table }

// Print snapshots the column, row, and footer slices before calling the sink,
// discarding any sink error. Referenced values, including values inside cells,
// are not deep copied.
func (collector *Collector) Print(model tblx.Table) {
	_ = collector.PrintChecked(model)
}

// PrintChecked snapshots the column, row, and footer slices before calling the
// current sink and returns any sink error. The snapshot is retained regardless
// of whether the sink returns an error.
func (collector *Collector) PrintChecked(model tblx.Table) error {
	snapshot := model
	snapshot.Columns = slices.Clone(model.Columns)
	snapshot.Rows = slices.Clone(model.Rows)
	for index, row := range snapshot.Rows {
		snapshot.Rows[index] = slices.Clone(row)
	}
	snapshot.Footer = slices.Clone(model.Footer)
	err := currentSink().Table(model, export.Options{})
	collector.tables = append(collector.tables, snapshot)
	return err
}

// Export writes all retained tables in print order without clearing the collector.
func (collector *Collector) Export(options export.Options) error {
	return export.WriteAll(collector.tables, options)
}
