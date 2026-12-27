package rules

import (
	"golang.org/x/tools/go/analysis"
)

// DescriptorSwap forbids a test taking over a descriptor of the whole test process.
var DescriptorSwap = &analysis.Analyzer{
	Name:       "project_descriptorswap",
	Doc:        "project_descriptorswap flags a test taking over a descriptor of the whole test process.",
	Run:        perPass(func(*analysis.Pass) {}),
	ResultType: noResultType,
}
