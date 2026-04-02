package semver_test

import (
	"fmt"
	"testing"

	"github.com/pjsoftware/go-semver"
)

var TestVersionStrings = []string{
	"0.0.1",
	"0.0.9",
	"0.0.10",
	"0.0.99",
	"0.0.999",
	"0.1.0",
	"1.0.0-alpha",
	"1.0.0-alpha.1",
	"1.0.0-alpha.beta",
	"1.0.0-beta+4321",
	"1.0.0-beta.2+1234",
	"1.0.0-beta.11+ABCD",
	"1.0.0-rc",
	"1.0.0-rc.1",
	"1.0.0",
}

func TestVersionCompare(t *testing.T) {
	testSV := []*semver.SemVer{}
	for _, vs := range TestVersionStrings {
		testSV = append(testSV, semver.NewSemanticVersionFrom(vs))
	}

	maxIdx := len(testSV) - 2
	for idx := 0; idx <= maxIdx; idx++ {
		a := testSV[idx]
		b := testSV[idx+1]
		cfWant := -1 // a < b
		cbWant := 1  // b > a
		t.Run(fmt.Sprintf("compare '%s' and '%s'", a.String(), b.String()), func(t *testing.T) {
			cf := semver.Compare(a, b)
			cb := semver.Compare(b, a)
			if cf != cfWant {
				t.Errorf("forward: got %d, expected %d", cf, cfWant)
			}
			if cb != cbWant {
				t.Errorf("backward: got %d, expected %d", cb, cbWant)
			}
		})
	}
}

func TestVersionBuild(t *testing.T) {
	t.Run("ignore build value", func(t *testing.T) {
		a := semver.NewSemanticVersionFrom("0.0.1+123456")
		b := semver.NewSemanticVersionFrom("0.0.1+7654321")
		comp := semver.Compare(a, b)
		if comp != 0 {
			t.Errorf("ignore build: got %d, want 0", comp)
		}
	})
}
