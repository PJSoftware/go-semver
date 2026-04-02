package semver

import (
	"fmt"
	"regexp"
)

// regex from https://semver.org/spec/v2.0.0.html
const rpSemVer = `(?P<major>0|[1-9]\d*)\.(?P<minor>0|[1-9]\d*)\.(?P<patch>0|[1-9]\d*)(?:-(?P<prerelease>(?:0|[1-9]\d*|\d*[a-zA-Z-][0-9a-zA-Z-]*)(?:\.(?:0|[1-9]\d*|\d*[a-zA-Z-][0-9a-zA-Z-]*))*))?(?:\+(?P<buildmetadata>[0-9a-zA-Z-]+(?:\.[0-9a-zA-Z-]+)*))?`

type SemVer struct {
	// version number numeric components
	major int
	minor int
	patch int

	// version number metadata components
	preRel string
	build  string
}

var reSemVer = regexp.MustCompile(rpSemVer)

// var reTooLong = regexp.MustCompile(rpVersion + `[.]` + rpDigit)
// var reLeadZero = regexp.MustCompile(`0` + rpDigit)

func NewSemanticVersionFrom(ver string) *SemVer {
	sv := &SemVer{
		major:  0,
		minor:  0,
		patch:  0,
		preRel: "",
		build:  "",
	}

	match := reSemVer.FindStringSubmatch(ver)
	if match == nil {
		panic(fmt.Sprintf("string '%s' is not in SemVer format", ver))
	}

	for len(match) < 6 {
		match = append(match, "")
	}

	sv.major = atoi(match[1])
	sv.minor = atoi(match[2])
	sv.patch = atoi(match[3])
	sv.preRel = match[4]
	sv.build = match[5]
	return sv
}

func ContainsVersion(str string) bool {
	return reSemVer.MatchString(str)
}

func FoundVersion(str string) string {
	if !ContainsVersion(str) {
		return ""
	}
	match := reSemVer.FindStringSubmatch(str)
	return match[0]
}

func (sv *SemVer) UpdateVersion(src string) string {
	nv := sv.String()
	return reSemVer.ReplaceAllString(src, nv)
}

func (sv *SemVer) String() string {
	str := fmt.Sprintf("%d.%d.%d", sv.major, sv.minor, sv.patch)
	if sv.preRel != "" {
		str += "-" + sv.preRel
	}
	if sv.build != "" {
		str += "+" + sv.build
	}
	return str
}

func (sv *SemVer) IncrementPatch() {
	sv.build = ""
	if sv.preRel != "" {
		sv.preRel = ""
		return
	}
	sv.patch += 1
}

func (sv *SemVer) IncrementMinor() {
	sv.build = ""
	sv.preRel = ""
	sv.patch = 0
	sv.minor += 1
}

func (sv *SemVer) IncrementMajor() {
	sv.build = ""
	sv.preRel = ""
	sv.patch = 0
	sv.minor = 0
	sv.major += 1
}
