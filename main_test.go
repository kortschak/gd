// Copyright ©2026 Dan Kortschak. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import "testing"

var longestTicksTests = []struct {
	name string
	s    string
	want int
}{
	{name: "empty", s: "", want: 0},
	{name: "none", s: "hello\n", want: 0},
	{name: "leading", s: "```\nhello", want: 3},
	{name: "middle", s: "a `b` ```` c", want: 4},
	{name: "trailing", s: "hello\n```", want: 3},
	{name: "trailing_shorter", s: "```hello`", want: 3},
	{name: "only", s: "````", want: 4},
}

func TestLongestTicks(t *testing.T) {
	for _, test := range longestTicksTests {
		t.Run(test.name, func(t *testing.T) {
			got := longestTicks(test.s)
			if got != test.want {
				t.Errorf("longestTicks(%q) = %d; want %d", test.s, got, test.want)
			}
		})
	}
}
