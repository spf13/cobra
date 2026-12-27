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
	"strings"
	"testing"
)

func TestRpadMatchesSprintf(t *testing.T) {
	for _, s := range []string{"", "a", "serve", "héllo", "日本語", "\xff\xfe", strings.Repeat("x", 40)} {
		for p := -20; p <= 50; p++ {
			want := fmt.Sprintf(fmt.Sprintf("%%-%ds", p), s)
			if got := rpad(s, p); got != want {
				t.Errorf("rpad(%q, %d) = %q, want %q", s, p, got, want)
			}
		}
	}
}

func usageTree(n int) *Command {
	root := &Command{Use: "root", Run: emptyRun}
	for i := 0; i < n; i++ {
		root.AddCommand(&Command{Use: fmt.Sprintf("command%02d [flags]", i), Short: "does a thing", Run: emptyRun})
	}
	root.SetOut(io.Discard)
	root.SetErr(io.Discard)
	return root
}

func BenchmarkUsage(b *testing.B) {
	root := usageTree(30)
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if err := root.Usage(); err != nil {
			b.Fatal(err)
		}
	}
}
