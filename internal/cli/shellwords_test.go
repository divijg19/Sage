package cli

import (
	"reflect"
	"testing"
)

func TestSplitCommandLine(t *testing.T) {
	cases := []struct {
		in   string
		want []string
	}{
		{"vim", []string{"vim"}},
		{"code --wait", []string{"code", "--wait"}},
		{`code --profile "Work Stuff"`, []string{"code", "--profile", "Work Stuff"}},
		{`"/opt/My Editor/bin/editor" --flag`, []string{"/opt/My Editor/bin/editor", "--flag"}},
		{`editor 'single quoted arg'`, []string{"editor", "single quoted arg"}},
		{`editor escaped\ space`, []string{"editor", "escaped space"}},
		{"  spaced\tout \n", []string{"spaced", "out"}},
		{`editor "a \"quote\""`, []string{"editor", `a "quote"`}},
		{"", nil},
	}
	for _, c := range cases {
		if got := splitCommandLine(c.in); !reflect.DeepEqual(got, c.want) {
			t.Fatalf("splitCommandLine(%q) = %#v, want %#v", c.in, got, c.want)
		}
	}
}
