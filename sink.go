package tabular

import (
	"fmt"
	"io"
	"os"
	"sync"
)

type Sink interface {
	Table(Table, ExportOptions) error
}
type StdoutSink struct{ Out io.Writer }

func (sink StdoutSink) Table(model Table, options ExportOptions) error {
	output := sink.Out
	if output == nil {
		output = os.Stdout
	}
	if rendered := model.Render(); rendered != "" {
		fmt.Fprintln(output, rendered)
	}
	return Export(model, options)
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
		once.Do(func() { defaultSinkState.Lock(); defaultSinkState.sink = previous; defaultSinkState.Unlock() })
	}
}
func currentSink() Sink {
	defaultSinkState.RLock()
	defer defaultSinkState.RUnlock()
	return defaultSinkState.sink
}
func Print(model Table) { _ = currentSink().Table(model, ExportOptions{}) }
func PrintAndExport(model Table, options ExportOptions) error {
	return currentSink().Table(model, options)
}
