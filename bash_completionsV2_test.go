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
	"testing"
)

func TestBashCompletionV2WithActiveHelp(t *testing.T) {
	c := &Command{Use: "c", Run: emptyRun}

	buf := new(bytes.Buffer)
	assertNoErr(t, c.GenBashCompletionV2(buf, true))
	output := buf.String()

	// check that active help is not being disabled
	activeHelpVar := activeHelpEnvVar(c.Name())
	checkOmit(t, output, fmt.Sprintf("%s=0", activeHelpVar))
}

func TestBashCompletionV2WordBreaks(t *testing.T) {
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skip("bash is not available")
	}

	c := &Command{Use: "c", Run: emptyRun}
	script := new(bytes.Buffer)
	assertNoErr(t, c.GenBashCompletionV2(script, true))

	// Simulate the _init_completion function of the bash-completion package:
	// split the last word at each word break which is not excluded with -n.
	script.WriteString(`
_init_completion() {
    local rest=${COMP_LINE##* } char
    words=(c)
    while [[ -n $rest ]]; do
        char=${rest:0:1}
        rest=${rest:1}
        if [[ $COMP_WORDBREAKS == *"$char"* && $2 != *"$char"* ]]; then
            words+=("$char" "")
        else
            ((${#words[@]} == 1)) && words+=("")
            words[${#words[@]}-1]+=$char
        fi
    done
    cword=$((${#words[@]} - 1))
    cur=${words[cword]}
}

# Simulate the program, which completes its only argument.
c() {
    [[ $# == 2 && $value == "$2"* ]] && echo "$value"
    echo ":0"
}

check() {
    COMP_WORDBREAKS=$1 COMP_LINE="c $2" COMP_TYPE=9 value=$3
    __start_c
    echo "${COMPREPLY[0]}"
}

shopt -s hostcomplete
check "=:@" group1@sub group1@subunit
check "=:@" user@host:pa user@host:path
check "=:@" scope:pkg@1 scope:pkg@1.2

shopt -u hostcomplete
check "=:@" group1@sub group1@subunit
check "=:" group1@sub group1@subunit
check "=:@" user@host:pa user@host:path
check "=:@" scope:pkg@1 scope:pkg@1.2
check "=:" scope:pkg@1 scope:pkg@1.2
check "=:" a:b=c a:b=cd
check "=:@" un unit
`)

	cmd := exec.Command(bash, "--noprofile", "--norc", "-s")
	cmd.Stdin = script
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("Unexpected error: %v\n%s", err, output)
	}

	// Only the text replaced by bash must be returned: what follows the last
	// word break, including the @ itself when hostcomplete is enabled.
	expected := "@subunit\npath\n@1.2\nsubunit\ngroup1@subunit\npath\n1.2\npkg@1.2\ncd\nunit\n"
	if got := string(output); got != expected {
		t.Errorf("Expected:\n%s\nGot:\n%s", expected, got)
	}
}
