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

	flag "github.com/spf13/pflag"
)

const nonRepeatableFlagAnnotation = "cobra_annotation_non_repeatable"

// MarkFlagNonRepeatable makes the command reject more than one occurrence of
// the named flag in a single invocation. Its long and short forms count as one
// flag. A marked persistent flag follows the commands that inherit it.
// Applications can still set the flag programmatically before invocation.
func (c *Command) MarkFlagNonRepeatable(name string) error {
	c.mergePersistentFlags()
	return c.Flags().SetAnnotation(name, nonRepeatableFlagAnnotation, []string{"true"})
}

type flagOccurrences struct {
	seen map[*flag.Flag]struct{}
}

func (o *flagOccurrences) parse(flags *flag.FlagSet, args []string) error {
	// Initialize attached Go flag sets before parsing the arguments with ParseAll.
	if err := flags.Parse(nil); err != nil || len(args) == 0 {
		return err
	}
	return flags.ParseAll(args, func(f *flag.Flag, value string) error {
		if _, marked := f.Annotations[nonRepeatableFlagAnnotation]; marked {
			if _, repeated := o.seen[f]; repeated {
				return fmt.Errorf("flag --%s cannot be specified more than once", f.Name)
			}
			if o.seen == nil {
				o.seen = make(map[*flag.Flag]struct{})
			}
			o.seen[f] = struct{}{}
		}
		return flags.Set(f.Name, value)
	})
}
