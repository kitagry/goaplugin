package slogdriver_test

import (
	"strings"
	"testing"

	"github.com/kitagry/goaplugin/slogdriver"
	"github.com/kitagry/goaplugin/slogdriver/testdata"

	"goa.design/goa/v3/codegen"
	"goa.design/goa/v3/codegen/generator"
	"goa.design/goa/v3/eval"
	"goa.design/goa/v3/expr"
	httpcodegen "goa.design/goa/v3/http/codegen"
)

func TestGenerate(t *testing.T) {
	httpcodegen.RunHTTPDSL(t, testdata.SimpleServiceDSL)

	roots := []eval.Root{expr.Root}
	files := generateFiles(t, roots)
	newFiles, err := slogdriver.Generate("", roots, files)
	if err != nil {
		t.Fatalf("generate error: %v", err)
	}
	newFilesCount := len(newFiles) - len(files)

	if newFilesCount != 1 {
		t.Errorf("invalid code: number of new files expected %d, got %d", 1, newFilesCount)
	}
}

func generateFiles(t *testing.T, roots []eval.Root) []*codegen.File {
	files, err := generator.Service("", roots)
	if err != nil {
		t.Fatalf("error in code generation: %v", err)
	}
	httpFiles, err := generator.Transport("", roots)
	if err != nil {
		t.Fatalf("error in HTTP code generation: %v", err)
	}
	files = append(files, httpFiles...)
	return files
}

// Cloud Logging reads httpRequest.latency as a protobuf Duration, whose JSON
// form is "0.0123s". time.Duration.String() ("12.3ms") is not parseable.
func TestGenerateLoggerFile_LatencyFormat(t *testing.T) {
	file := slogdriver.GenerateLoggerFile("")

	var src string
	for _, s := range file.SectionTemplates {
		src += s.Source
	}

	if strings.Contains(src, "time.Since(start).String()") {
		t.Error("latency must not use time.Duration.String(): Cloud Logging cannot parse e.g. \"12.3ms\"")
	}
	if !strings.Contains(src, "slogdriver.MakeLatency(time.Since(start), true)") {
		t.Error("latency should be built with slogdriver.MakeLatency")
	}
}
