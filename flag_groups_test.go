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
	"strings"
	"testing"
)

func TestValidateFlagGroups(t *testing.T) {
	getCmd := func() *Command {
		c := &Command{
			Use: "testcmd",
			Run: func(cmd *Command, args []string) {
			}}
		// Define lots of flags to utilize for testing.
		for _, v := range []string{"a", "b", "c", "d"} {
			c.Flags().String(v, "", "")
		}
		for _, v := range []string{"e", "f", "g"} {
			c.PersistentFlags().String(v, "", "")
		}
		subC := &Command{
			Use: "subcmd",
			Run: func(cmd *Command, args []string) {
			}}
		subC.Flags().String("subonly", "", "")
		c.AddCommand(subC)
		return c
	}

	// Each test case uses a unique command from the function above.
	testcases := []struct {
		desc                        string
		flagGroupsRequired          []string
		flagGroupsOneRequired       []string
		flagGroupsExclusive         []string
		subCmdFlagGroupsRequired    []string
		subCmdFlagGroupsOneRequired []string
		subCmdFlagGroupsExclusive   []string
		args                        []string
		expectErr                   string
	}{
		{
			desc: "No flags no problem",
		}, {
			desc:                "No flags no problem even with conflicting groups",
			flagGroupsRequired:  []string{"a b"},
			flagGroupsExclusive: []string{"a b"},
		}, {
			desc:               "Required flag group not satisfied",
			flagGroupsRequired: []string{"a b c"},
			args:               []string{"--a=foo"},
			expectErr:          "if any flags in the group [a b c] are set they must all be set; missing [b c]",
		}, {
			desc:                  "One-required flag group not satisfied",
			flagGroupsOneRequired: []string{"a b"},
			args:                  []string{"--c=foo"},
			expectErr:             "at least one of the flags in the group [a b] is required",
		}, {
			desc:                "Exclusive flag group not satisfied",
			flagGroupsExclusive: []string{"a b c"},
			args:                []string{"--a=foo", "--b=foo"},
			expectErr:           "if any flags in the group [a b c] are set none of the others can be; [a b] were all set",
		}, {
			desc:               "Multiple required flag group not satisfied returns first error",
			flagGroupsRequired: []string{"a b c", "a d"},
			args:               []string{"--c=foo", "--d=foo"},
			expectErr:          `if any flags in the group [a b c] are set they must all be set; missing [a b]`,
		}, {
			desc:                  "Multiple one-required flag group not satisfied returns first error",
			flagGroupsOneRequired: []string{"a b", "d e"},
			args:                  []string{"--c=foo", "--f=foo"},
			expectErr:             `at least one of the flags in the group [a b] is required`,
		}, {
			desc:                "Multiple exclusive flag group not satisfied returns first error",
			flagGroupsExclusive: []string{"a b c", "a d"},
			args:                []string{"--a=foo", "--c=foo", "--d=foo"},
			expectErr:           `if any flags in the group [a b c] are set none of the others can be; [a c] were all set`,
		}, {
			desc:               "Validation of required groups occurs on groups in sorted order",
			flagGroupsRequired: []string{"a d", "a b", "a c"},
			args:               []string{"--a=foo"},
			expectErr:          `if any flags in the group [a b] are set they must all be set; missing [b]`,
		}, {
			desc:                  "Validation of one-required groups occurs on groups in sorted order",
			flagGroupsOneRequired: []string{"d e", "a b", "f g"},
			args:                  []string{"--c=foo"},
			expectErr:             `at least one of the flags in the group [a b] is required`,
		}, {
			desc:                "Validation of exclusive groups occurs on groups in sorted order",
			flagGroupsExclusive: []string{"a d", "a b", "a c"},
			args:                []string{"--a=foo", "--b=foo", "--c=foo"},
			expectErr:           `if any flags in the group [a b] are set none of the others can be; [a b] were all set`,
		}, {
			desc:                "Persistent flags utilize required and exclusive groups and can fail required groups",
			flagGroupsRequired:  []string{"a e", "e f"},
			flagGroupsExclusive: []string{"f g"},
			args:                []string{"--a=foo", "--f=foo", "--g=foo"},
			expectErr:           `if any flags in the group [a e] are set they must all be set; missing [e]`,
		}, {
			desc:                  "Persistent flags utilize one-required and exclusive groups and can fail one-required groups",
			flagGroupsOneRequired: []string{"a b", "e f"},
			flagGroupsExclusive:   []string{"e f"},
			args:                  []string{"--e=foo"},
			expectErr:             `at least one of the flags in the group [a b] is required`,
		}, {
			desc:                "Persistent flags utilize required and exclusive groups and can fail mutually exclusive groups",
			flagGroupsRequired:  []string{"a e", "e f"},
			flagGroupsExclusive: []string{"f g"},
			args:                []string{"--a=foo", "--e=foo", "--f=foo", "--g=foo"},
			expectErr:           `if any flags in the group [f g] are set none of the others can be; [f g] were all set`,
		}, {
			desc:                "Persistent flags utilize required and exclusive groups and can pass",
			flagGroupsRequired:  []string{"a e", "e f"},
			flagGroupsExclusive: []string{"f g"},
			args:                []string{"--a=foo", "--e=foo", "--f=foo"},
		}, {
			desc:                  "Persistent flags utilize one-required and exclusive groups and can pass",
			flagGroupsOneRequired: []string{"a e", "e f"},
			flagGroupsExclusive:   []string{"f g"},
			args:                  []string{"--a=foo", "--e=foo", "--f=foo"},
		}, {
			desc:                     "Subcmds can use required groups using inherited flags",
			subCmdFlagGroupsRequired: []string{"e subonly"},
			args:                     []string{"subcmd", "--e=foo", "--subonly=foo"},
		}, {
			desc:                        "Subcmds can use one-required groups using inherited flags",
			subCmdFlagGroupsOneRequired: []string{"e subonly"},
			args:                        []string{"subcmd", "--e=foo", "--subonly=foo"},
		}, {
			desc:                        "Subcmds can use one-required groups using inherited flags and fail one-required groups",
			subCmdFlagGroupsOneRequired: []string{"e subonly"},
			args:                        []string{"subcmd"},
			expectErr:                   "at least one of the flags in the group [e subonly] is required",
		}, {
			desc:                      "Subcmds can use exclusive groups using inherited flags",
			subCmdFlagGroupsExclusive: []string{"e subonly"},
			args:                      []string{"subcmd", "--e=foo", "--subonly=foo"},
			expectErr:                 "if any flags in the group [e subonly] are set none of the others can be; [e subonly] were all set",
		}, {
			desc:                      "Subcmds can use exclusive groups using inherited flags and pass",
			subCmdFlagGroupsExclusive: []string{"e subonly"},
			args:                      []string{"subcmd", "--e=foo"},
		}, {
			desc:                     "Flag groups not applied if not found on invoked command",
			subCmdFlagGroupsRequired: []string{"e subonly"},
			args:                     []string{"--e=foo"},
		},
	}
	for _, tc := range testcases {
		t.Run(tc.desc, func(t *testing.T) {
			c := getCmd()
			sub := c.Commands()[0]
			for _, flagGroup := range tc.flagGroupsRequired {
				c.MarkFlagsRequiredTogether(strings.Split(flagGroup, " ")...)
			}
			for _, flagGroup := range tc.flagGroupsOneRequired {
				c.MarkFlagsOneRequired(strings.Split(flagGroup, " ")...)
			}
			for _, flagGroup := range tc.flagGroupsExclusive {
				c.MarkFlagsMutuallyExclusive(strings.Split(flagGroup, " ")...)
			}
			for _, flagGroup := range tc.subCmdFlagGroupsRequired {
				sub.MarkFlagsRequiredTogether(strings.Split(flagGroup, " ")...)
			}
			for _, flagGroup := range tc.subCmdFlagGroupsOneRequired {
				sub.MarkFlagsOneRequired(strings.Split(flagGroup, " ")...)
			}
			for _, flagGroup := range tc.subCmdFlagGroupsExclusive {
				sub.MarkFlagsMutuallyExclusive(strings.Split(flagGroup, " ")...)
			}
			c.SetArgs(tc.args)
			err := c.Execute()
			switch {
			case err == nil && len(tc.expectErr) > 0:
				t.Errorf("Expected error %q but got nil", tc.expectErr)
			case err != nil && err.Error() != tc.expectErr:
				t.Errorf("Expected error %q but got %q", tc.expectErr, err)
			}
		})
	}
}

func TestFlagGroupsDoNotLeakAcrossCommands(t *testing.T) {
	newTree := func() (*Command, *Command, *Command) {
		root := &Command{Use: "root", Run: emptyRun}
		root.PersistentFlags().String("p1", "", "")
		root.PersistentFlags().String("p2", "", "")
		root.Flags().String("local", "", "")

		sub1 := &Command{Use: "sub1", Run: emptyRun}
		sub1.Flags().String("file", "", "")

		sub2 := &Command{Use: "sub2", Run: emptyRun}
		sub2.Flags().String("file", "", "")
		sub2.Flags().String("local", "", "")

		root.AddCommand(sub1, sub2)
		return root, sub1, sub2
	}

	t.Run("subcommand persistent flag groups do not leak upward or sideways", func(t *testing.T) {
		root, sub1, _ := newTree()
		sub1.MarkFlagsMutuallyExclusive("p1", "p2")
		sub1.MarkFlagsOneRequired("p1", "p2")

		if _, err := executeCommand(root, "--p1=a", "--p2=b"); err != nil {
			t.Errorf("sub1 flag group leaked upward to root: %v", err)
		}
		if _, err := executeCommand(root, "sub2", "--p1=a", "--p2=b"); err != nil {
			t.Errorf("sub1 flag group leaked sideways to sub2: %v", err)
		}
		if _, err := executeCommand(root, "sub2"); err != nil {
			t.Errorf("sub1 one-required group leaked sideways to sub2: %v", err)
		}
		if _, err := executeCommand(root, "sub1", "--p1=a", "--p2=b"); err == nil {
			t.Errorf("expected sub1 mutually-exclusive group to still fail on sub1")
		}
	})

	t.Run("subcommand persistent+local flag group does not break sibling with same local flag name", func(t *testing.T) {
		root, sub1, _ := newTree()
		sub1.MarkFlagsRequiredTogether("p1", "file")

		if _, err := executeCommand(root, "sub2", "--p1=a", "--file=b"); err != nil {
			t.Errorf("sub1 flag group broke sub2 with same-named local flag: %v", err)
		}
		if _, err := executeCommand(root, "sub1", "--p1=a"); err == nil {
			t.Errorf("expected sub1 required-together group to fail when --file is missing")
		}
	})

	t.Run("parent local+persistent flag group does not break child with same local flag name", func(t *testing.T) {
		root, _, _ := newTree()
		root.MarkFlagsRequiredTogether("local", "p1")

		if _, err := executeCommand(root, "sub2", "--p1=a", "--local=b"); err != nil {
			t.Errorf("root local+persistent flag group broke sub2 with same-named local flag: %v", err)
		}
	})

	t.Run("parent persistent flag group still inherited by subcommands", func(t *testing.T) {
		root, _, _ := newTree()
		root.MarkFlagsMutuallyExclusive("p1", "p2")

		if _, err := executeCommand(root, "sub2", "--p1=a", "--p2=b"); err == nil {
			t.Errorf("expected root persistent mutually-exclusive group to apply to sub2")
		}
	})

	t.Run("subcommand mutually-exclusive group does not leak into sibling completion", func(t *testing.T) {
		root, sub1, _ := newTree()
		sub1.MarkFlagsMutuallyExclusive("p1", "p2")

		out, err := executeCommand(root, ShellCompNoDescRequestCmd, "sub2", "--p1=a", "--")
		if err != nil {
			t.Fatalf("unexpected completion error: %v", err)
		}
		if !strings.Contains(out, "--p2\n") {
			t.Errorf("expected --p2 to remain suggested on sub2, got:\n%s", out)
		}
	})
}
