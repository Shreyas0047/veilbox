// Package cli provides shared output helpers for the veil command.
package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"text/tabwriter"
)

// Printer renders CLI output in either plain text or JSON mode.
type Printer struct {
	Out  io.Writer
	JSON bool
}

// NewPrinter constructs a printer writing to w.
func NewPrinter(w io.Writer, jsonMode bool) *Printer {
	return &Printer{Out: w, JSON: jsonMode}
}

// PrintJSON marshals v and writes it as indented JSON.
func (p *Printer) PrintJSON(v any) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(p.Out, string(data))
	return err
}

// TabWriter returns a tabwriter bound to the printer output.
func (p *Printer) TabWriter(minwidth, tabwidth, padding int, padchar byte, flags uint) *tabwriter.Writer {
	return tabwriter.NewWriter(p.Out, minwidth, tabwidth, padding, padchar, flags)
}
