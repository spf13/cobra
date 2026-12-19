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
	"os/exec"
	"strings"
	"testing"
)

func TestPwshCompletionNoActiveHelp(t *testing.T) {
	c := &Command{Use: "c", Run: emptyRun}

	buf := new(bytes.Buffer)
	assertNoErr(t, c.GenPowerShellCompletion(buf))
	output := buf.String()

	// check that active help is being disabled
	activeHelpVar := activeHelpEnvVar(c.Name())
	check(t, output, fmt.Sprintf("${env:%s}=0", activeHelpVar))
}

func TestPwshCompletionOutputGuards(t *testing.T) {
	for _, includeDesc := range []bool{false, true} {
		t.Run(fmt.Sprintf("includeDesc=%t", includeDesc), func(t *testing.T) {
			buf := new(bytes.Buffer)
			genPowerShellComp(buf, "c", includeDesc)

			// Check the generated template without requiring PowerShell. Ignore
			// comments and whitespace so wording and indentation can change.
			var fields []string
			for _, line := range strings.Split(buf.String(), "\n") {
				if !strings.HasPrefix(strings.TrimSpace(line), "#") {
					fields = append(fields, strings.Fields(line)...)
				}
			}
			output := strings.Join(fields, " ")

			// These operations must occur in order: normalize scalar output,
			// guard empty output before indexing, return for directive-only
			// output, and remove only the last line (not equal-valued completions).
			for _, want := range []string{
				`[Array]$Directives = $Out`,
				`$Directive = 0 if ($Directives.Count -gt 0) { $DirectiveStr = $Directives[-1].TrimStart(':')`,
				`if ($Directives.Count -le 1) {`,
				`if (($Directive -band $ShellCompDirectiveNoFileComp) -ne 0 -and $PSVersionTable.PSVersion -ge [version]'7.7.0') { return $null } return }`,
				`$Out = $Directives | Select-Object -First ($Directives.Count - 1)`,
			} {
				index := strings.Index(output, want)
				if index < 0 {
					t.Fatalf("generated completion is missing or misorders %q", want)
				}
				output = output[index+len(want):]
			}
		})
	}
}

func TestPwshDirectiveOnlyFileCompletion(t *testing.T) {
	pwsh, err := exec.LookPath("pwsh")
	if err != nil {
		t.Skip("pwsh not found")
	}

	// With no candidates, only the directive decides whether PowerShell
	// should suggest the one file matching the prefix.
	var script bytes.Buffer
	script.WriteString(`
$ErrorActionPreference = 'Stop'
if ($PSVersionTable.PSVersion -lt [version]'7.7.0') { exit 77 }
New-Item -ItemType File -Path marker.txt | Out-Null
function cobraprobe { $env:COBRA_TEST_REPLY }
`)
	genPowerShellComp(&script, "cobraprobe", false)
	script.WriteString(`
$line = 'cobraprobe mark'
foreach ($directive in ':0', ':4', ':6') {
    $env:COBRA_TEST_REPLY = $directive
    $results = [System.Management.Automation.CommandCompletion]::CompleteInput($line, $line.Length, $null).CompletionMatches
    if ($directive -eq ':0') {
        if ($results.Count -ne 1 -or $results[0].CompletionText -notlike '*marker.txt') {
            throw 'Expected default file completion for :0'
        }
    } elseif ($results.Count -ne 0) {
        throw "Unexpected file completion for $directive"
    }
}
`)
	cmd := exec.Command(pwsh, "-NoProfile", "-NonInteractive", "-Command", script.String())
	cmd.Dir = t.TempDir()
	out, err := cmd.CombinedOutput()
	if exit, ok := err.(*exec.ExitError); ok && exit.ExitCode() == 77 {
		t.Skip("suppressing file completion requires PowerShell 7.7 or later")
	}
	if err != nil {
		t.Fatalf("PowerShell completion: %v\n%s", err, out)
	}
}
