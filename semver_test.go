package semver_test

import (
	"fmt"
	"testing"

	"github.com/pjsoftware/go-semver"
)

func TestSemVerPassthrough(t *testing.T) {
	var tests = []string{
		"0.0.1",
		"0.0.1",
		"1.0.2",
		"11.22.3",
		"11.22.33",
		"11.22.333",
		"0.9.3-alpha",
		"0.9.4-beta+002",
		"0.9.5+003",
	}

	for _, ver := range tests {
		testName := ver
		t.Run(testName, func(t *testing.T) {
			got := semver.NewSemanticVersionFrom(ver).String()
			if got != ver {
				t.Errorf("got %s, want %s", got, ver)
			}
		})
	}
}

func testValues(maj, min, pat int, pre, build string) (string, string) {
	ver := fmt.Sprintf("%d.%d.%d", maj, min, pat)
	if pre != "" {
		ver += "-" + pre
	}
	if build != "" {
		ver += "+" + build
	}

	want := fmt.Sprintf(
		"&semver.SemVer{major:%d, minor:%d, patch:%d, preRel:\"%s\", build:\"%s\"}",
		maj, min, pat,
		pre, build,
	)

	return ver, want
}

func TestSemVerParsing(t *testing.T) {
	ver, want := testValues(1, 2, 3, "beta.4.5", "001.20240408")
	t.Run(ver, func(t *testing.T) {
		sv := semver.NewSemanticVersionFrom(ver)
		got := fmt.Sprintf("%#v", sv)
		if got != want {
			t.Errorf("got %s, want %s", got, want)
		}
		ev := "1.2.3-beta.4.5+001.20240408"
		gv := sv.String()
		if ev != gv {
			t.Errorf("got %s, want %s", gv, ev)
		}
	})
}

func TestSemVerParseBuild(t *testing.T) {
	ver, want := testValues(1, 2, 3, "", "002.20240408")
	t.Run(ver, func(t *testing.T) {
		sv := semver.NewSemanticVersionFrom(ver)
		got := fmt.Sprintf("%#v", sv)
		if got != want {
			t.Errorf("got %s, want %s", got, want)
		}
		ev := "1.2.3+002.20240408"
		gv := sv.String()
		if ev != gv {
			t.Errorf("got %s, want %s", gv, ev)
		}
	})
}

func TestSemVerPanic(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Errorf("NewSemanticVersionFrom() with mal-formatted string did not panic")
		}
	}()
	semver.NewSemanticVersionFrom("not-a-1.1-version")
}
