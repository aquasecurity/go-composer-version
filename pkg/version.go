package composer

import (
	"fmt"
	"regexp"
	"strings"
)

// The regular expressions below are ported from composer/semver 3.6.0
// (src/VersionParser.php). PCRE's possessive quantifiers are written as plain
// ones: every one of them is followed by something that can't match what they
// would give back, so they don't change which strings match.
//
// PCRE's \s also matches the vertical tab, Go's doesn't, so phpSpace is used instead.
const (
	phpSpace = `\t\n\v\f\r `

	// modifierRegex matches the pre-release part of a version (sort of).
	// An underscore, a dot or nothing at all are accepted in place of the hyphen,
	// only the stabilities known to Composer may precede a number, and
	// numeric-only pre-release identifiers are not supported.
	modifierRegex = `[._-]?(?:(stable|beta|b|RC|alpha|a|patch|pl|p)((?:[.-]?\d+)*)?)?([.-]?dev)?`

	stabilitiesRegex = `stable|RC|beta|alpha|dev`
)

var (
	aliasRegexp            = regexp.MustCompile(`^([^,` + phpSpace + `]+) +as +([^,` + phpSpace + `]+)$`)
	stabilityFlagRegexp    = regexp.MustCompile(`(?i)@(?:` + stabilitiesRegex + `)$`)
	buildMetadataRegexp    = regexp.MustCompile(`^([^,` + phpSpace + `+]+)\+[^` + phpSpace + `]+$`)
	classicalVersionRegexp = regexp.MustCompile(`(?i)^v?(\d{1,5})(\.\d+)?(\.\d+)?(\.\d+)?` + modifierRegex + `$`)
	dateVersionRegexp      = regexp.MustCompile(`(?i)^v?(\d{4}(?:[.:-]?\d{2}){1,6}(?:[.:-]?\d{1,3}){0,2})` + modifierRegex + `$`)
	nonDigitRegexp         = regexp.MustCompile(`\D`)
	devBranchRegexp        = regexp.MustCompile(`(?i)(.*?)[.-]?dev$`)
	branchRegexp           = regexp.MustCompile(`(?i)^v?(\d+)(\.(?:\d+|[xX*]))?(\.(?:\d+|[xX*]))?(\.(?:\d+|[xX*]))?$`)
	referenceRegexp        = regexp.MustCompile(`#.+$`)
	stabilityRegexp        = regexp.MustCompile(`(?i)` + modifierRegex + `(?:\+.*)?$`)
)

// Version represents a Composer version, normalized the way Composer's
// VersionParser::normalize does it.
type Version struct {
	original   string
	normalized string
}

// NewVersion parses a given version and returns an instance of Version.
func NewVersion(s string) (Version, error) {
	return Parse(s)
}

// Parse normalizes a version following VersionParser::normalize from
// composer/semver, e.g. "v2.4.6-p1" becomes "2.4.6.0-patch1".
// It returns an error for strings that Composer rejects, such as "1.0.0.0.0",
// "1.0.0-x" or "6.0.0-GM".
//
// Branch names such as "dev-main" or "1.x-dev" are valid Composer versions and
// are accepted as well.
func Parse(s string) (Version, error) {
	normalized, err := normalize(s, "")
	if err != nil {
		return Version{}, err
	}
	return Version{
		original:   s,
		normalized: normalized,
	}, nil
}

// String returns the version as it was given.
func (v Version) String() string {
	return v.original
}

// Normalized returns the version normalized by Composer's rules,
// e.g. "2.4.6.0-patch1" for "2.4.6-p1".
func (v Version) Normalized() string {
	return v.normalized
}

// Compare compares this version to another one. It returns -1, 0 or 1 if the
// version is smaller than, equal to or larger than the other one, using PHP's
// version_compare on the normalized versions like Composer does.
//
// Two different branches (e.g. "dev-foo" and "dev-bar") are not comparable in
// Composer: version_compare returns 0 for them, while Equal, LessThan and
// GreaterThan all report false.
func (v Version) Compare(o Version) int {
	return phpVersionCompare(v.normalized, o.normalized)
}

// Equal tests if two versions are equal, like Composer's Comparator::equalTo.
func (v Version) Equal(o Version) bool {
	return compareVersions(v, "==", o)
}

// GreaterThan tests if this version is greater than another version, like
// Composer's Comparator::greaterThan.
func (v Version) GreaterThan(o Version) bool {
	return compareVersions(v, ">", o)
}

// GreaterThanOrEqual tests if this version is greater than or equal to another
// version, like Composer's Comparator::greaterThanOrEqualTo.
func (v Version) GreaterThanOrEqual(o Version) bool {
	return compareVersions(v, ">=", o)
}

// LessThan tests if this version is less than another version, like Composer's
// Comparator::lessThan.
func (v Version) LessThan(o Version) bool {
	return compareVersions(v, "<", o)
}

// LessThanOrEqual tests if this version is less than or equal to another
// version, like Composer's Comparator::lessThanOrEqualTo.
func (v Version) LessThanOrEqual(o Version) bool {
	return compareVersions(v, "<=", o)
}

// compareVersions ports Comparator::compare, which matches the constraint
// "operator v2" against "== v1" with branches made comparable.
func compareVersions(v1 Version, operator string, v2 Version) bool {
	switch operator {
	case "!=":
		return versionCompare(v1.normalized, v2.normalized, operator, true)
	case "==":
		return versionCompare(v2.normalized, v1.normalized, operator, true)
	default:
		return versionCompare(v1.normalized, v2.normalized, operator, true)
	}
}

// versionCompare ports Constraint::versionCompare. Branches (versions starting
// with "dev-") are only equal to themselves. Unless compareBranches is set, a
// branch never matches anything else.
func versionCompare(a, b, operator string, compareBranches bool) bool {
	aIsBranch := strings.HasPrefix(a, "dev-")
	bIsBranch := strings.HasPrefix(b, "dev-")

	if operator == "!=" && (aIsBranch || bIsBranch) {
		return a != b
	}

	if aIsBranch && bIsBranch {
		return operator == "==" && a == b
	}

	// when branches are not comparable, we make sure dev branches never match anything
	if !compareBranches && (aIsBranch || bIsBranch) {
		return false
	}

	return phpVersionCompareOp(a, b, operator)
}

// phpTrim trims the characters PHP's trim() removes by default.
func phpTrim(s string) string {
	return strings.Trim(s, " \t\n\r\x00\x0B")
}

// normalize ports VersionParser::normalize. fullVersion is the complete
// version string, used to give more context in the error, and defaults to
// version when empty.
func normalize(version, fullVersion string) (string, error) {
	version = phpTrim(version)
	origVersion := version
	if fullVersion == "" {
		fullVersion = version
	}

	// strip off aliasing
	if m := aliasRegexp.FindStringSubmatch(version); m != nil {
		version = m[1]
	}

	// strip off stability flag
	if loc := stabilityFlagRegexp.FindStringIndex(version); loc != nil {
		version = version[:loc[0]]
	}

	// normalize master/trunk/default branches to dev-name for BC with 1.x as these used to be valid constraints
	switch version {
	case "master", "trunk", "default":
		version = "dev-" + version
	}

	// if requirement is branch-like, use full name
	if len(version) >= 4 && strings.EqualFold(version[:4], "dev-") {
		return "dev-" + version[4:], nil
	}

	// strip off build metadata
	if m := buildMetadataRegexp.FindStringSubmatch(version); m != nil {
		version = m[1]
	}

	var matches []string
	var index int
	if m := classicalVersionRegexp.FindStringSubmatch(version); m != nil {
		// match classical versioning
		version = m[1] + orDefault(m[2], ".0") + orDefault(m[3], ".0") + orDefault(m[4], ".0")
		matches, index = m, 5
	} else if m := dateVersionRegexp.FindStringSubmatch(version); m != nil {
		// match date(time) based versioning
		version = nonDigitRegexp.ReplaceAllString(m[1], ".")
		matches, index = m, 2
	}

	// add version modifiers if a version was matched
	if matches != nil {
		if matches[index] != "" {
			if matches[index] == "stable" {
				return version, nil
			}
			version += "-" + expandStability(matches[index]) + strings.TrimLeft(matches[index+1], ".-")
		}

		if matches[index+2] != "" {
			version += "-dev"
		}

		return version, nil
	}

	// match dev branches
	if m := devBranchRegexp.FindStringSubmatch(version); m != nil {
		normalized := normalizeBranch(m[1])
		// a branch ending with -dev is only valid if it is numeric
		// if it gets prefixed with dev- it means the branch name should
		// have had a dev- prefix already when passed to normalize
		if !strings.Contains(normalized, "dev-") {
			return normalized, nil
		}
	}

	extraMessage := ""
	quoted := regexp.QuoteMeta(version)
	if regexp.MustCompile(` +as +` + quoted + `(?:@(?:` + stabilitiesRegex + `))?$`).MatchString(fullVersion) {
		extraMessage = fmt.Sprintf(` in "%s", the alias must be an exact version`, fullVersion)
	} else if regexp.MustCompile(`^` + quoted + `(?:@(?:` + stabilitiesRegex + `))? +as +`).MatchString(fullVersion) {
		extraMessage = fmt.Sprintf(` in "%s", the alias source must be an exact version, if it is a branch name you should prefix it with dev-`, fullVersion)
	}

	return "", fmt.Errorf(`invalid version string "%s"%s`, origVersion, extraMessage)
}

// normalizeBranch ports VersionParser::normalizeBranch, e.g. "2.1.x" becomes
// "2.1.9999999.9999999-dev" and "feature" becomes "dev-feature".
func normalizeBranch(name string) string {
	name = phpTrim(name)

	if m := branchRegexp.FindStringSubmatch(name); m != nil {
		version := ""
		for i := 1; i < 5; i++ {
			if m[i] == "" {
				version += ".x"
				continue
			}
			version += strings.NewReplacer("*", "x", "X", "x").Replace(m[i])
		}
		return strings.ReplaceAll(version, "x", "9999999") + "-dev"
	}

	return "dev-" + name
}

// normalizeDefaultBranch ports VersionParser::normalizeDefaultBranch, which
// Composer's Semver::sort uses to put default branches last.
func normalizeDefaultBranch(name string) string {
	switch name {
	case "dev-master", "dev-default", "dev-trunk":
		return "9999999-dev"
	}
	return name
}

// parseStability ports VersionParser::parseStability and returns one of
// "stable", "RC", "beta", "alpha" or "dev".
func parseStability(version string) string {
	version = referenceRegexp.ReplaceAllString(version, "")

	if strings.HasPrefix(version, "dev-") || strings.HasSuffix(version, "-dev") {
		return "dev"
	}

	m := stabilityRegexp.FindStringSubmatch(strings.ToLower(version))
	if m == nil {
		return "stable"
	}

	if m[3] != "" {
		return "dev"
	}

	switch m[1] {
	case "beta", "b":
		return "beta"
	case "alpha", "a":
		return "alpha"
	case "rc":
		return "RC"
	}

	return "stable"
}

// expandStability ports VersionParser::expandStability.
func expandStability(stability string) string {
	stability = strings.ToLower(stability)

	switch stability {
	case "a":
		return "alpha"
	case "b":
		return "beta"
	case "p", "pl":
		return "patch"
	case "rc":
		return "RC"
	}
	return stability
}

func orDefault(s, def string) string {
	if s == "" {
		return def
	}
	return s
}
