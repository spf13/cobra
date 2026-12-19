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
	stdflag "flag"
	"strings"
	"testing"
)

func TestNonRepeatableFlagAliases(t *testing.T) {
	for _, args := range [][]string{
		{"--name=first", "--name=second"},
		{"--name=first", "-nsecond"},
	} {
		cmd := &Command{Use: "app", Run: emptyRun}
		cmd.Flags().StringP("name", "n", "", "name")
		assertNoErr(t, cmd.MarkFlagNonRepeatable("name"))
		if _, err := executeCommand(cmd, args...); err == nil || !strings.Contains(err.Error(), "--name cannot be specified more than once") {
			t.Fatalf("execute %v: got %v, want a repeated flag error", args, err)
		}
	}
}

func TestNonRepeatableBooleanFlag(t *testing.T) {
	cmd := &Command{Use: "app", Run: emptyRun}
	cmd.Flags().BoolP("force", "f", false, "force")
	assertNoErr(t, cmd.MarkFlagNonRepeatable("force"))
	if _, err := executeCommand(cmd, "-ff"); err == nil || !strings.Contains(err.Error(), "--force cannot be specified more than once") {
		t.Fatalf("got %v, want a repeated shorthand error", err)
	}
}

func TestNonRepeatableFlagStateIsScoped(t *testing.T) {
	cmd := &Command{Use: "app", Run: emptyRun}
	name := cmd.Flags().String("name", "", "name")
	tags := cmd.Flags().StringSlice("tag", nil, "tag")
	assertNoErr(t, cmd.MarkFlagNonRepeatable("name"))
	assertNoErr(t, cmd.Flags().Set("name", "from config"))

	_, err := executeCommand(cmd, "--name=first", "--tag=one", "--tag=two", "--", "--name=positional")
	assertNoErr(t, err)
	if *name != "first" || strings.Join(*tags, ",") != "one,two" || strings.Join(cmd.Flags().Args(), " ") != "--name=positional" {
		t.Fatalf("got name %q, tags %v, args %v", *name, *tags, cmd.Flags().Args())
	}

	_, err = executeCommand(cmd, "--name=second")
	assertNoErr(t, err)
	if *name != "second" {
		t.Fatalf("got name %q on the second execution", *name)
	}

	if _, err := executeCommand(cmd, "--name=bad", "--name=repeat"); err == nil {
		t.Fatal("expected a repeated flag error")
	}
	_, err = executeCommand(cmd, "--name=retry")
	assertNoErr(t, err)
	if *name != "retry" {
		t.Fatalf("got name %q on retry", *name)
	}
}

func TestNonRepeatableFlagAcrossTraversal(t *testing.T) {
	root := &Command{Use: "app", TraverseChildren: true}
	root.PersistentFlags().StringP("name", "n", "", "name")
	assertNoErr(t, root.MarkFlagNonRepeatable("name"))
	root.AddCommand(&Command{Use: "child", Run: emptyRun})
	if _, err := executeCommand(root, "--name=parent", "child", "-nchild"); err == nil || !strings.Contains(err.Error(), "--name cannot be specified more than once") {
		t.Fatalf("got %v, want a repeated persistent flag error", err)
	}
	_, err := executeCommand(root, "child", "--name=single")
	assertNoErr(t, err)
}

func TestNonRepeatableFlagCompletion(t *testing.T) {
	for _, tc := range []struct {
		name string
		args []string
		want string
	}{
		{"single before child", []string{"--name=parent", "child"}, "candidate\n:4\n"},
		{"single after child", []string{"child", "--name=child"}, "candidate\n:4\n"},
		{"repeated across commands", []string{"--name=parent", "child", "--name=child"}, ":0\n"},
		{"repeated within child", []string{"child", "--name=first", "--name=second"}, ":0\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := &Command{Use: "app", TraverseChildren: true}
			root.PersistentFlags().String("name", "", "name")
			assertNoErr(t, root.MarkFlagNonRepeatable("name"))
			root.AddCommand(&Command{
				Use: "child",
				Run: emptyRun,
				ValidArgsFunction: func(*Command, []string, string) ([]Completion, ShellCompDirective) {
					return []Completion{"candidate"}, ShellCompDirectiveNoFileComp
				},
			})
			args := append([]string{ShellCompRequestCmd}, tc.args...)
			out, err := executeCommand(root, append(args, "")...)
			assertNoErr(t, err)
			if !strings.HasPrefix(out, tc.want) {
				t.Fatalf("got %q, want prefix %q", out, tc.want)
			}
		})
	}
}

func TestNonRepeatableFlagAllowsShadowedFlag(t *testing.T) {
	root := &Command{Use: "app", TraverseChildren: true}
	parentName := root.PersistentFlags().String("name", "", "parent name")
	assertNoErr(t, root.MarkFlagNonRepeatable("name"))
	child := &Command{Use: "child", Run: emptyRun}
	childName := child.Flags().String("name", "", "child name")
	root.AddCommand(child)
	assertNoErr(t, child.MarkFlagNonRepeatable("name"))
	_, err := executeCommand(root, "--name=parent", "child", "--name=child")
	assertNoErr(t, err)
	if *parentName != "parent" || *childName != "child" {
		t.Fatalf("parent name %q, child name %q", *parentName, *childName)
	}
}

func TestNonRepeatableFlagInitializesGoFlags(t *testing.T) {
	goFlags := stdflag.NewFlagSet("go", stdflag.ContinueOnError)
	value := goFlags.String("go-value", "", "value from standard library")
	cmd := &Command{Use: "app", Run: emptyRun}
	cmd.Flags().AddGoFlagSet(goFlags)
	cmd.Flags().String("name", "", "name")
	assertNoErr(t, cmd.MarkFlagNonRepeatable("name"))
	_, err := executeCommand(cmd, "--name=single", "--go-value=preserved")
	assertNoErr(t, err)
	if !goFlags.Parsed() || *value != "preserved" {
		t.Fatalf("Go flag state = (%v, %q)", goFlags.Parsed(), *value)
	}
}

func TestNonRepeatableSliceFlagNameCompletion(t *testing.T) {
	for _, tc := range []struct {
		name string
		args []string
		want bool
	}{
		{"first use after programmatic set", nil, true},
		{"long name", []string{"--tag=a"}, false},
		{"shorthand before child", []string{"-t", "a", "child"}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := &Command{Use: "app", Run: emptyRun, TraverseChildren: true}
			root.PersistentFlags().StringSliceP("tag", "t", nil, "tag")
			root.PersistentFlags().StringSlice("target", nil, "target")
			assertNoErr(t, root.MarkFlagNonRepeatable("tag"))
			assertNoErr(t, root.PersistentFlags().Set("tag", "default"))
			root.AddCommand(&Command{Use: "child", Run: emptyRun})

			args := append([]string{ShellCompNoDescRequestCmd}, tc.args...)
			out, err := executeCommand(root, append(args, "--target=a", "--ta")...)
			assertNoErr(t, err)
			if strings.Contains(out, "--tag\n") != tc.want || !strings.Contains(out, "--target\n") {
				t.Fatalf("unexpected flag completions: %q", out)
			}
		})
	}
}
