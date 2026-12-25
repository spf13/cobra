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

package cobra

import (
	"bytes"
	"fmt"
	"io"
	"os/exec"
	"strings"
	"testing"
)

func TestZshCompletionWithActiveHelp(t *testing.T) {
	c := &Command{Use: "c", Run: emptyRun}

	buf := new(bytes.Buffer)
	assertNoErr(t, c.GenZshCompletion(buf))
	output := buf.String()

	// check that active help is not being disabled
	activeHelpVar := activeHelpEnvVar(c.Name())
	checkOmit(t, output, fmt.Sprintf("%s=0", activeHelpVar))
}

func TestZshCompletionFlagPrefix(t *testing.T) {
	c := &Command{Use: "mycli", Run: emptyRun}

	scripts := []struct {
		name string
		gen  func(io.Writer) error
	}{
		{name: "with_desc", gen: c.GenZshCompletion},
		{name: "no_desc", gen: c.GenZshCompletionNoDesc},
	}

	for _, sc := range scripts {
		t.Run(sc.name, func(t *testing.T) {
			buf := new(bytes.Buffer)
			assertNoErr(t, sc.gen(buf))
			script := buf.String()

			check(t, script, `[[ "${(Q)lastParam}" =~ '^-[^=]*=' ]]`)
			checkOmit(t, script, `[[ "${lastParam}" =~ '-.*=' ]]`)
		})
	}
}

func TestZshCompletionFlagPrefixExecution(t *testing.T) {
	if _, err := exec.LookPath("zsh"); err != nil {
		t.Skip("zsh not available in PATH")
	}

	c := &Command{Use: "mycli", Run: emptyRun}

	scripts := []struct {
		name string
		gen  func(io.Writer) error
	}{
		{name: "with_desc", gen: c.GenZshCompletion},
		{name: "no_desc", gen: c.GenZshCompletionNoDesc},
	}

	tests := []struct {
		name       string
		words      []string
		mockOut    string
		describeRC int
		wantOutput string
	}{
		{
			name:       "long flag with comma-separated key=value",
			words:      []string{"mycli", "--set=k1=v1,"},
			mockOut:    "k1=v1,k2=v2\nk1=v1,k2=v3\n:4",
			wantOutput: "DESCRIBE_PREFIX=--set=",
		},
		{
			name:       "long flag with key= value",
			words:      []string{"mycli", "--set=k1="},
			mockOut:    "k1=v1\nk1=v2\n:4",
			wantOutput: "DESCRIBE_PREFIX=--set=",
		},
		{
			name:       "long flag with multiple equals in value",
			words:      []string{"mycli", "--set=k1=v1,k2=v"},
			mockOut:    "k1=v1,k2=v2\n:4",
			wantOutput: "DESCRIBE_PREFIX=--set=",
		},
		{
			name:       "short flag with equals in value",
			words:      []string{"mycli", "-s=k1=v1,"},
			mockOut:    "k1=v1,k2=v2\n:4",
			wantOutput: "DESCRIBE_PREFIX=-s=",
		},
		{
			name:       "combined short flags with equals in value",
			words:      []string{"mycli", "-as=k1=v1,"},
			mockOut:    "k1=v1,k2=v2\n:4",
			wantOutput: "DESCRIBE_PREFIX=-as=",
		},
		{
			name:       "hyphenated long flag with equals in value",
			words:      []string{"mycli", "--my-flag=k1=v1,"},
			mockOut:    "k1=v1,k2=v2\n:4",
			wantOutput: "DESCRIBE_PREFIX=--my-flag=",
		},
		{
			name:       "ordinary flag with empty value",
			words:      []string{"mycli", "--set="},
			mockOut:    "k1=v1\n:4",
			wantOutput: "DESCRIBE_PREFIX=--set=",
		},
		{
			name:       "ordinary flag with simple value",
			words:      []string{"mycli", "--set=k1"},
			mockOut:    "k1=v1\n:4",
			wantOutput: "DESCRIBE_PREFIX=--set=",
		},
		{
			name:       "space-separated flag value with equals",
			words:      []string{"mycli", "--set", "k1=v1,"},
			mockOut:    "k1=v1,k2=v2\n:4",
			wantOutput: "DESCRIBE_PREFIX=",
		},
		{
			name:       "space-separated flag value with hyphen and equals",
			words:      []string{"mycli", "--set", "my-key=v"},
			mockOut:    "my-key=val1\n:4",
			wantOutput: "DESCRIBE_PREFIX=",
		},
		{
			name:       "positional arg with hyphen and equals",
			words:      []string{"mycli", "my-arg=v"},
			mockOut:    "my-arg=val1\n:4",
			wantOutput: "DESCRIBE_PREFIX=",
		},
		{
			name:       "double-quoted flag token with equals in value",
			words:      []string{"mycli", `"--set=k1=v1"`},
			mockOut:    "k1=v1\n:4",
			wantOutput: "DESCRIBE_PREFIX=--set=",
		},
		{
			name:       "single-quoted flag token with equals in value",
			words:      []string{"mycli", `'--set=k1=v1'`},
			mockOut:    "k1=v1\n:4",
			wantOutput: "DESCRIBE_PREFIX=--set=",
		},
		{
			name:       "escaped leading hyphen with equals in value",
			words:      []string{"mycli", `\--set=k1=v1,`},
			mockOut:    "k1=v1,k2=v2\n:4",
			wantOutput: "DESCRIBE_PREFIX=--set=",
		},
		{
			name:       "quoted value after equals",
			words:      []string{"mycli", `--set="k1=v1"`},
			mockOut:    "k1=v1\n:4",
			wantOutput: "DESCRIBE_PREFIX=--set=",
		},
		{
			name:       "escaped equals inside value",
			words:      []string{"mycli", `--set=k1\=v1,`},
			mockOut:    "k1=v1,k2=v2\n:4",
			wantOutput: "DESCRIBE_PREFIX=--set=",
		},
		{
			name:       "single-quoted flag with shell metacharacter",
			words:      []string{"mycli", `'--foo$bar=k1=v1'`},
			mockOut:    "k1=v1\n:4",
			wantOutput: "DESCRIBE_PREFIX=--foo$bar=",
		},
		{
			name:       "default file completion with equals in value",
			words:      []string{"mycli", "--file=a=b"},
			mockOut:    ":0",
			describeRC: 1,
			wantOutput: "DESCRIBE_PREFIX=--file=\nARGUMENTS=*:filename:_files -P --file=",
		},
		{
			name:       "file extension filter with equals in value",
			words:      []string{"mycli", "--ext=a=b"},
			mockOut:    "txt\n:8",
			wantOutput: `ARGUMENTS=*:filename:_files -g \*.txt -P --ext=`,
		},
		{
			name:       "directory filter with equals in value",
			words:      []string{"mycli", "--dir=a=b"},
			mockOut:    ":16",
			wantOutput: "ARGUMENTS=*:dirname:_files -/ -P --dir=",
		},
	}

	zshQuote := func(s string) string {
		return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
	}

	for _, sc := range scripts {
		buf := new(bytes.Buffer)
		assertNoErr(t, sc.gen(buf))
		script := buf.String()

		for _, tc := range tests {
			t.Run(sc.name+"/"+tc.name, func(t *testing.T) {
				quotedWords := make([]string, len(tc.words))
				for i, w := range tc.words {
					quotedWords[i] = zshQuote(w)
				}

				harness := fmt.Sprintf(`
compdef() { :; }
compadd() { :; }
%s
mycli() {
    printf '%%s\n' %s
}
_describe() {
    local prefix=""
    local i=1
    while (( i <= $# )); do
        if [[ "${argv[i]}" == "-P" && $((i + 1)) -le $# ]]; then
            prefix="${argv[i+1]}"
            break
        fi
        (( i++ ))
    done
    print -r -- "DESCRIBE_PREFIX=${prefix}"
    return %d
}
_arguments() {
    print -r -- "ARGUMENTS=$*"
}
words=(%s)
CURRENT=%d
_mycli
`, script, zshQuote(tc.mockOut), tc.describeRC, strings.Join(quotedWords, " "), len(tc.words))

				cmd := exec.Command("zsh", "-f")
				cmd.Stdin = strings.NewReader(harness)
				out, err := cmd.CombinedOutput()
				if err != nil {
					t.Fatalf("zsh execution failed: %v\noutput:\n%s", err, string(out))
				}

				got := strings.TrimSpace(string(out))
				if got != tc.wantOutput {
					t.Errorf("got:\n%s\nwant:\n%s", got, tc.wantOutput)
				}
			})
		}
	}
}
