// Command driver is the go vet tool that runs the kit's project rules:
//
//	go vet -vettool=<built driver> ./...
//
// go-qa (go-qa-ci, configured by qa/go-qa.toml) builds it for each run and uses it as go vet's
// tool over the root module; go-qa-ci's driver registers its bundled analyzers beside the rules
// here. What the rules take from the repository (layout.json: its launchers) is read here, so
// the rules name nothing of one installation. The kit has no launcher aliases, so its layout
// lists none.
package main

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/LongTermSupport/go-qa-ci/driver"
	"golang.org/x/tools/go/analysis"

	"github.com/LongTermSupport/lts-agentic-go-kit/qa/rules"
)

//go:embed layout.json
var layoutJSON []byte

// loadLayout is the layout data describes; a key the rules do not know is an error, so a
// misspelt key cannot turn a check off unseen.
func loadLayout(data []byte) (rules.Layout, error) {
	var layout struct {
		ShellAliases []string `json:"shellAliases"`
		AliasAdvice  string   `json:"aliasAdvice"`
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&layout); err != nil {
		return rules.Layout{}, fmt.Errorf("layout.json: %w", err)
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return rules.Layout{}, errors.New("layout.json: text after the layout")
	}
	return rules.Layout{ShellAliases: layout.ShellAliases, AliasAdvice: layout.AliasAdvice}, nil
}

func analyzers(layout rules.Layout) []*analysis.Analyzer {
	return rules.All(layout)
}

// run loads the layout from data and hands the rules built from it to drive, which is the
// driver's Main and does not return; it returns 1, with the loader's error on stderr, when the
// layout is refused.
func run(data []byte, stderr io.Writer, drive func(...*analysis.Analyzer)) int {
	layout, err := loadLayout(data)
	if err != nil {
		if _, werr := fmt.Fprintln(stderr, "driver:", err); werr != nil {
			return 1
		}
		return 1
	}
	drive(analyzers(layout)...)
	return 0
}

func main() {
	os.Exit(run(layoutJSON, os.Stderr, driver.Main))
}
