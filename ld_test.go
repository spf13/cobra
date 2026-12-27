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
	"math/rand"
	"testing"
)

// ldReference is the previous full-matrix implementation.
func ldReference(s, t string) int {
	d := make([][]int, len(s)+1)
	for i := range d {
		d[i] = make([]int, len(t)+1)
		d[i][0] = i
	}
	for j := range d[0] {
		d[0][j] = j
	}
	for j := 1; j <= len(t); j++ {
		for i := 1; i <= len(s); i++ {
			if s[i-1] == t[j-1] {
				d[i][j] = d[i-1][j-1]
				continue
			}
			min := d[i-1][j]
			if d[i][j-1] < min {
				min = d[i][j-1]
			}
			if d[i-1][j-1] < min {
				min = d[i-1][j-1]
			}
			d[i][j] = min + 1
		}
	}
	return d[len(s)][len(t)]
}

func TestLdMatchesReference(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	word := func() string {
		b := make([]byte, r.Intn(100)) // crosses the 64-int stack buffer
		for i := range b {
			b[i] = "abcd-"[r.Intn(5)]
		}
		return string(b)
	}
	for i := 0; i < 5000; i++ {
		s, u := word(), word()
		if got, want := ld(s, u, false), ldReference(s, u); got != want {
			t.Fatalf("ld(%q, %q) = %d, want %d", s, u, got, want)
		}
	}
}

func suggestionsTree(n int) *Command {
	root := &Command{Use: "root", Run: emptyRun}
	for i := 0; i < n; i++ {
		root.AddCommand(&Command{Use: fmt.Sprintf("command%02d [flags]", i), Short: "does a thing", Run: emptyRun})
	}
	root.SetOut(io.Discard)
	root.SetErr(io.Discard)
	return root
}

var suggestionsSink []string

func BenchmarkSuggestionsFor(b *testing.B) {
	root := suggestionsTree(30)
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		suggestionsSink = root.SuggestionsFor("comand07")
	}
}
