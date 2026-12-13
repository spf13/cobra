// Copyright 2013-2023 The Cobra Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package doc

import (
	"bytes"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

func TestGenYamlDoc(t *testing.T) {
	// We generate on s subcommand so we have both subcommands and parents
	buf := new(bytes.Buffer)
	if err := GenYaml(echoCmd, buf); err != nil {
		t.Fatal(err)
	}
	output := buf.String()

	checkStringContains(t, output, echoCmd.Long)
	checkStringContains(t, output, echoCmd.Example)
	checkStringContains(t, output, "boolone")
	checkStringContains(t, output, "rootflag")
	checkStringContains(t, output, rootCmd.Short)
	checkStringContains(t, output, echoSubCmd.Short)
	checkStringContains(t, output, fmt.Sprintf("- %s - %s", echoSubCmd.CommandPath(), echoSubCmd.Short))
}

func TestGenYamlCustomLinkHandler(t *testing.T) {
	tests := []struct {
		name    string
		cmd     *cobra.Command
		handler func(string) string
		want    []string
	}{
		{
			name:    "prefix handler receives filenames",
			cmd:     echoCmd,
			handler: func(s string) string { return "/reference/" + s },
			want: []string{
				"- /reference/root.yaml - " + rootCmd.Short,
				"- /reference/root_echo_times.yaml - " + timesCmd.Short,
			},
		},
		{
			name: "extension-stripping handler from the docs",
			cmd:  echoCmd,
			handler: func(name string) string {
				base := strings.TrimSuffix(name, path.Ext(name))
				return "/commands/" + strings.ToLower(base) + "/"
			},
			want: []string{
				"- /commands/root/ - " + rootCmd.Short,
				"- /commands/root_echo_times/ - " + timesCmd.Short,
			},
		},
		{
			name:    "command without a parent",
			cmd:     rootCmd,
			handler: func(s string) string { return "/reference/" + s },
			want: []string{
				"- /reference/root_echo.yaml - " + echoCmd.Short,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var received []string
			handler := func(s string) string {
				received = append(received, s)
				return tt.handler(s)
			}

			buf := new(bytes.Buffer)
			if err := GenYamlCustom(tt.cmd, buf, handler); err != nil {
				t.Fatal(err)
			}
			output := buf.String()

			for _, want := range tt.want {
				checkStringContains(t, output, want)
			}
			if len(received) == 0 {
				t.Fatal("linkHandler was never called")
			}
			for _, name := range received {
				if strings.Contains(name, " ") || !strings.HasSuffix(name, ".yaml") {
					t.Errorf("linkHandler got %q, want a filename without spaces ending in .yaml", name)
				}
			}
		})
	}
}

func TestGenYamlPlainKeepsCommandPaths(t *testing.T) {
	want := []string{
		"- " + rootCmd.CommandPath() + " - " + rootCmd.Short,
		"- " + timesCmd.CommandPath() + " - " + timesCmd.Short,
	}

	buf := new(bytes.Buffer)
	if err := GenYaml(echoCmd, buf); err != nil {
		t.Fatal(err)
	}
	for _, w := range want {
		checkStringContains(t, buf.String(), w)
	}
	checkStringOmits(t, buf.String(), ".yaml - ")

	tmpdir := t.TempDir()
	if err := GenYamlTree(rootCmd, tmpdir); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(tmpdir, "root_echo.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range want {
		checkStringContains(t, string(got), w)
	}
	checkStringOmits(t, string(got), ".yaml - ")
}

func TestGenYamlTreeCustomLinkHandler(t *testing.T) {
	tmpdir := t.TempDir()
	handler := func(s string) string { return "/reference/" + s }
	if err := GenYamlTreeCustom(rootCmd, tmpdir, func(string) string { return "" }, handler); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(tmpdir, "root_echo.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	checkStringContains(t, string(got), "- /reference/root.yaml - "+rootCmd.Short)
	checkStringContains(t, string(got), "- /reference/root_echo_times.yaml - "+timesCmd.Short)
}

func TestGenYamlNoTag(t *testing.T) {
	rootCmd.DisableAutoGenTag = true
	defer func() { rootCmd.DisableAutoGenTag = false }()

	buf := new(bytes.Buffer)
	if err := GenYaml(rootCmd, buf); err != nil {
		t.Fatal(err)
	}
	output := buf.String()

	checkStringOmits(t, output, "Auto generated")
}

func TestGenYamlTree(t *testing.T) {
	c := &cobra.Command{Use: "do [OPTIONS] arg1 arg2"}

	tmpdir, err := os.MkdirTemp("", "test-gen-yaml-tree")
	if err != nil {
		t.Fatalf("Failed to create tmpdir: %s", err.Error())
	}
	defer os.RemoveAll(tmpdir)

	if err := GenYamlTree(c, tmpdir); err != nil {
		t.Fatalf("GenYamlTree failed: %s", err.Error())
	}

	if _, err := os.Stat(filepath.Join(tmpdir, "do.yaml")); err != nil {
		t.Fatalf("Expected file 'do.yaml' to exist")
	}
}

func TestGenYamlDocRunnable(t *testing.T) {
	// Testing a runnable command: should contain the "usage" field
	buf := new(bytes.Buffer)
	if err := GenYaml(rootCmd, buf); err != nil {
		t.Fatal(err)
	}
	output := buf.String()

	checkStringContains(t, output, "usage: "+rootCmd.Use)
}

func BenchmarkGenYamlToFile(b *testing.B) {
	file, err := os.CreateTemp("", "")
	if err != nil {
		b.Fatal(err)
	}
	defer os.Remove(file.Name())
	defer file.Close()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if err := GenYaml(rootCmd, file); err != nil {
			b.Fatal(err)
		}
	}
}
