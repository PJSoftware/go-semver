package semver

import (
	"regexp"
	"strings"
)

type svComparable interface {
	int | string
}

var reNumeric = regexp.MustCompile(`^\d+$`)

// Compare() is used to compare two *SemVer objects. It returns -1 if a < b, 1 if a > b, and 0 if a == b
func Compare(a, b *SemVer) int {
	if a.major != b.major {
		return cmp(a.major, b.major)
	}
	if a.minor != b.minor {
		return cmp(a.minor, b.minor)
	}
	if a.patch != b.patch {
		return cmp(a.patch, b.patch)
	}
	return cmpPreRelease(a.preRel, b.preRel)
}

func cmpPreRelease(a, b string) int {
	if a == b {
		return 0
	}
	if a != "" && b == "" {
		return -1
	}
	if a == "" && b != "" {
		return 1
	}

	aList := strings.Split(a, ".")
	bList := strings.Split(b, ".")

	maxIdx := max(len(aList), len(bList)) - 1
	for idx := 0; idx <= maxIdx; idx++ {
		an := nth(aList, idx)
		bn := nth(bList, idx)
		cv := cmpField(an, bn)
		if cv != 0 {
			return cv
		}
	}
	return 0
}

func cmpField(a, b string) int {
	if a == b {
		return 0
	}
	if a != "" && b == "" {
		return 1
	}
	if a == "" && b != "" {
		return -1
	}

	if reNumeric.MatchString(a) && reNumeric.MatchString(b) {
		aN := atoi(a)
		bN := atoi(b)
		return cmp(aN, bN)
	}
	return cmp(a, b)
}

func nth(lst []string, n int) string {
	if n < len(lst) {
		return lst[n]
	}
	return ""
}

func cmp[T svComparable](a, b T) int {
	if a > b {
		return 1
	} else if a < b {
		return -1
	} else {
		return 0
	}
}

func max[T svComparable](a, b T) T {
	if a > b {
		return a
	}
	return b
}
