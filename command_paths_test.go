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
	"fmt"
	"io"
	"testing"
)

func TestMaxCommandPathLen(t *testing.T) {
	root := &Command{Use: "root"}
	mid := &Command{Use: "mid"}
	a, long := &Command{Use: "a"}, &Command{Use: "much-longer-name [flags]"}
	root.AddCommand(mid)
	mid.AddCommand(a, long)
	if want := len(long.CommandPath()); mid.commandsMaxCommandPathLen != want {
		t.Fatalf("after add: got %d, want %d", mid.commandsMaxCommandPathLen, want)
	}
	mid.RemoveCommand(long)
	if want := len(a.CommandPath()); mid.commandsMaxCommandPathLen != want {
		t.Fatalf("after remove: got %d, want %d", mid.commandsMaxCommandPathLen, want)
	}
}

func registrationTree(n int) *Command {
	root := &Command{Use: "root", Run: emptyRun}
	for i := 0; i < n; i++ {
		root.AddCommand(&Command{Use: fmt.Sprintf("command%02d [flags]", i), Short: "does a thing", Run: emptyRun})
	}
	root.SetOut(io.Discard)
	root.SetErr(io.Discard)
	return root
}

// A fresh tree per iteration, like a CLI process that executes once.
func BenchmarkColdExecute(b *testing.B) {
	for _, n := range []int{10, 50, 200} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				root := registrationTree(n)
				root.SetArgs([]string{"command09"})
				if err := root.Execute(); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
