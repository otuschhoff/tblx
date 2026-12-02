package output

import (
	"io"
	"os"
	"sync"

	"github.com/otuschhoff/tblx"
	"github.com/otuschhoff/tblx/cli"
	"github.com/otuschhoff/tblx/export"
)

type Sink interface {
	Table(tblx.Table, export.Options) error
}

type StdoutSink struct{ Out io.Writer }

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

var defaultSinkState = struct {
	sync.RWMutex
	sink Sink
}{sink: StdoutSink{}}

func SetDefaultSink(sink Sink) (restore func()) {
	if sink == nil {
		sink = StdoutSink{}
	}
	defaultSinkState.Lock()
	previous := defaultSinkState.sink
	defaultSinkState.sink = sink
	defaultSinkState.Unlock()
	var once sync.Once
	return func() {
		once.Do(func() {
			defaultSinkState.Lock()
			defaultSinkState.sink = previous
			defaultSinkState.Unlock()
		})
	}
}

func currentSink() Sink {
	defaultSinkState.RLock()
	defer defaultSinkState.RUnlock()
	return defaultSinkState.sink
}

func Print(model tblx.Table) { _ = currentSink().Table(model, export.Options{}) }

func PrintAndExport(model tblx.Table, options export.Options) error {
	return currentSink().Table(model, options)
}

type Collector struct{ tables []tblx.Table }

func (collector *Collector) Print(model tblx.Table) {
	Print(model)
	collector.tables = append(collector.tables, model)
}

func (collector *Collector) Export(options export.Options) error {
	return export.WriteAll(collector.tables, options)
}
