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

var inlineURITests = []struct {
	name string
	uri  string
	want string
}{
	{
		name: "svg",
		uri:  "data:image/svg+xml,<svg>\n<text>(a b)</text>\n</svg>\n",
		want: "data:image/svg+xml;base64,PHN2Zz4KPHRleHQ+KGEgYik8L3RleHQ+Cjwvc3ZnPgo=",
	},
	{
		name: "png",
		uri:  "data:image/png;base64,iVBORw0KGgo=",
		want: "data:image/png;base64,iVBORw0KGgo=",
	},
	{
		name: "jpeg",
		uri:  "data:image/jpeg;base64,/9j/4AAQ",
		want: "data:image/jpeg;base64,/9j/4AAQ",
	},
}

func TestInlineURI(t *testing.T) {
	for _, test := range inlineURITests {
		t.Run(test.name, func(t *testing.T) {
			got := inlineURI(test.uri)
			if got != test.want {
				t.Errorf("inlineURI(%q) = %q; want %q", test.uri, got, test.want)
			}
		})
	}
}
