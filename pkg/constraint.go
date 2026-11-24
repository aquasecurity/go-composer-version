package composer

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// The parsing below is ported from VersionParser::parseConstraints and
// VersionParser::parseConstraint in composer/semver 3.6.0, and the matching from
// Constraint::matchSpecific and MultiConstraint::matches.

// versionRegex matches a version inside a tilde, caret or hyphen constraint.
// Groups 1 to 4 are the numbers, 5 to 7 the modifier (stability, its numbers
// and the dev suffix) and 8 a ".x-dev" wildcard.
const versionRegex = `v?(\d+)(?:\.(\d+))?(?:\.(\d+))?(?:\.(\d+))?(?:` + modifierRegex + `|\.([xX*][.-]?dev))(?:\+[^` + phpSpace + `]+)?`

var (
	orSplitRegexp            = regexp.MustCompile(`[` + phpSpace + `]*\|\|?[` + phpSpace + `]*`)
	constraintStabilityRegex = regexp.MustCompile(`(?i)^([^,` + phpSpace + `]*?)@(` + stabilitiesRegex + `)$`)
	devReferenceRegexp       = regexp.MustCompile(`(?i)^(dev-[^,` + phpSpace + `@]+?|[^,` + phpSpace + `@]+?\.x-dev)#.+$`)
	matchAllRegexp           = regexp.MustCompile(`(?i)^(v)?[xX*](\.[xX*])*$`)
	tildeRegexp              = regexp.MustCompile(`(?i)^~>?` + versionRegex + `$`)
	caretRegexp              = regexp.MustCompile(`(?i)^\^` + versionRegex + `($)`)
	xRangeRegexp             = regexp.MustCompile(`^v?(\d+)(?:\.(\d+))?(?:\.(\d+))?(?:\.[xX*])+$`)
	hyphenRegexp             = regexp.MustCompile(`(?i)^(?P<from>` + versionRegex + `) +- +(?P<to>` + versionRegex + `)($)`)
	basicRegexp              = regexp.MustCompile(`^(<>|!=|>=?|<=?|==?)?[` + phpSpace + `]*(.*)`)
	devRecoveryRegexp        = regexp.MustCompile(`^[0-9a-zA-Z./-]+$`)
	modifierSuffixRegexp     = regexp.MustCompile(`(?i)-` + modifierRegex + `$`)
)

// operators maps every operator Composer accepts to the one it is stored as.
var operators = map[string]string{
	"=":  "==",
	"==": "==",
	"<":  "<",
	"<=": "<=",
	">":  ">",
	">=": ">=",
	"<>": "!=",
	"!=": "!=",
}

// Constraints is one or more constraint that a Composer version can be
// checked against.
type Constraints struct {
	// constraints holds the OR groups, each of them a list of constraints that
	// must all match.
	constraints [][]constraint
	original    string
}

type constraint struct {
	// operator is one of "==", "!=", "<", "<=", ">" and ">=", or empty for a
	// constraint that matches every version.
	operator string
	version  string
}

func (c constraint) matchAll() bool {
	return c.operator == ""
}

// NewConstraints parses the given string and returns an instance of Constraints.
// It follows VersionParser::parseConstraints from composer/semver: "," and " "
// separate constraints that must all match, "||" and "|" separate alternatives.
func NewConstraints(v string) (Constraints, error) {
	var groups [][]constraint
	for _, orConstraint := range orSplitRegexp.Split(phpTrim(v), -1) {
		var group []constraint
		for _, andConstraint := range splitAnd(orConstraint) {
			cs, err := parseConstraint(andConstraint)
			if err != nil {
				return Constraints{}, err
			}
			group = append(group, cs...)
		}
		groups = append(groups, group)
	}

	return Constraints{
		constraints: optimizeConstraints(groups),
		original:    v,
	}, nil
}

// splitAnd splits an OR group into the constraints that must all match,
// porting this preg_split pattern, which Go's regexp can't express:
//
//	(?<!^|as|[=>< ,]) *(?<!-)[, ](?!-) *(?!,|as|$)
//
// A comma or a space separates two constraints, unless it follows an operator,
// a comma, the start of the string or "as", sits next to a hyphen (a hyphen
// range), or comes before a comma, "as" or the end of the string.
func splitAnd(s string) []string {
	var parts []string
	last := 0
	for p := 1; p < len(s); p++ {
		if end, ok := matchAndSeparator(s, p); ok {
			parts = append(parts, s[last:p])
			last = end
			p = end - 1
		}
	}
	return append(parts, s[last:])
}

// matchAndSeparator reports whether the separator pattern of splitAnd matches
// at offset p, and where the match ends. Like PCRE it tries the longest runs
// of spaces first.
func matchAndSeparator(s string, p int) (int, bool) {
	if p == 0 || strings.HasSuffix(s[:p], "as") || strings.IndexByte("=>< ,", s[p-1]) >= 0 {
		return 0, false
	}

	for q := p + countSpaces(s, p); q >= p; q-- {
		if q >= len(s) || (s[q] != ',' && s[q] != ' ') || s[q-1] == '-' {
			continue
		}
		r := q + 1
		if r < len(s) && s[r] == '-' {
			continue
		}
		for e := r + countSpaces(s, r); e >= r; e-- {
			if e == len(s) || s[e] == ',' || strings.HasPrefix(s[e:], "as") {
				continue
			}
			return e, true
		}
	}
	return 0, false
}

func countSpaces(s string, p int) int {
	n := 0
	for p+n < len(s) && s[p+n] == ' ' {
		n++
	}
	return n
}

// parseConstraint ports VersionParser::parseConstraint.
func parseConstraint(c string) ([]constraint, error) {
	original := c

	// strip off aliasing
	if m := aliasRegexp.FindStringSubmatch(c); m != nil {
		c = m[1]
	}

	// strip @stability flags, and keep it for later use
	stabilityModifier := ""
	if m := constraintStabilityRegex.FindStringSubmatch(c); m != nil {
		c = orDefault(m[1], "*")
		if m[2] != "stable" {
			stabilityModifier = m[2]
		}
	}

	// get rid of #refs as those are used by composer only
	if m := devReferenceRegexp.FindStringSubmatch(c); m != nil {
		c = m[1]
	}

	if m := matchAllRegexp.FindStringSubmatch(c); m != nil {
		if m[1] != "" || m[2] != "" {
			return []constraint{{operator: ">=", version: "0.0.0.0-dev"}}, nil
		}
		return []constraint{{}}, nil
	}

	// Tilde Range
	//
	// Like wildcard constraints, unsuffixed tilde constraints say that they must be greater than the previous
	// version, to ensure that unstable instances of the current version are allowed. However, if a stability
	// suffix is added to the constraint, then a >= match on the current version is used instead.
	if m := tildeRegexp.FindStringSubmatch(c); m != nil {
		if strings.HasPrefix(c, "~>") {
			return nil, fmt.Errorf(`could not parse version constraint %s: invalid operator "~>", you probably meant to use the "~" operator`, c)
		}

		// Work out which position in the version we are operating at
		position := 1
		switch {
		case m[4] != "":
			position = 4
		case m[3] != "":
			position = 3
		case m[2] != "":
			position = 2
		}

		// when matching 2.x-dev or 3.0.x-dev we have to shift the second or third number, despite no second/third number matching above
		if m[8] != "" {
			position++
		}

		// Calculate the stability suffix
		stabilitySuffix := ""
		if m[5] == "" && m[7] == "" && m[8] == "" {
			stabilitySuffix = "-dev"
		}

		lowVersion, err := normalize((c + stabilitySuffix)[1:], "")
		if err != nil {
			return nil, err
		}

		// For upper bound, we increment the position of one more significance,
		// but highPosition = 0 would be illegal
		highPosition := max(1, position-1)
		highVersion, _ := manipulateVersionString(m, highPosition, 1, "0")

		return []constraint{
			{operator: ">=", version: lowVersion},
			{operator: "<", version: highVersion + "-dev"},
		}, nil
	}

	// Caret Range
	//
	// Allows changes that do not modify the left-most non-zero digit in the [major, minor, patch] tuple.
	// In other words, this allows patch and minor updates for versions 1.0.0 and above, patch updates for
	// versions 0.X >=0.1.0, and no updates for versions 0.0.X
	if m := caretRegexp.FindStringSubmatch(c); m != nil {
		// Work out which position in the version we are operating at
		position := 3
		if m[1] != "0" || m[2] == "" {
			position = 1
		} else if m[2] != "0" || m[3] == "" {
			position = 2
		}

		// Calculate the stability suffix
		stabilitySuffix := ""
		if m[5] == "" && m[7] == "" && m[8] == "" {
			stabilitySuffix = "-dev"
		}

		lowVersion, err := normalize((c + stabilitySuffix)[1:], "")
		if err != nil {
			return nil, err
		}

		// For upper bound, we increment the position of one more significance,
		// but highPosition = 0 would be illegal
		highVersion, _ := manipulateVersionString(m, position, 1, "0")

		return []constraint{
			{operator: ">=", version: lowVersion},
			{operator: "<", version: highVersion + "-dev"},
		}, nil
	}

	// X Range
	//
	// Any of X, x, or * may be used to "stand in" for one of the numeric values in the [major, minor, patch] tuple.
	// A partial version range is treated as an X-Range, so the special character is in fact optional.
	if m := xRangeRegexp.FindStringSubmatch(c); m != nil {
		position := 1
		switch {
		case m[3] != "":
			position = 3
		case m[2] != "":
			position = 2
		}

		lowVersion, _ := manipulateVersionString(m, position, 0, "0")
		highVersion, _ := manipulateVersionString(m, position, 1, "0")
		lowVersion += "-dev"
		highVersion += "-dev"

		if lowVersion == "0.0.0.0-dev" {
			return []constraint{{operator: "<", version: highVersion}}, nil
		}

		return []constraint{
			{operator: ">=", version: lowVersion},
			{operator: "<", version: highVersion},
		}, nil
	}

	// Hyphen Range
	//
	// Specifies an inclusive set. If a partial version is provided as the first version in the inclusive range,
	// then the missing pieces are replaced with zeroes. If a partial version is provided as the second version in
	// the inclusive range, then all versions that start with the supplied parts of the tuple are accepted, but
	// nothing that would be greater than the provided tuple parts.
	if m := hyphenRegexp.FindStringSubmatch(c); m != nil {
		from, to := m[hyphenRegexp.SubexpIndex("from")], m[hyphenRegexp.SubexpIndex("to")]

		// Calculate the stability suffix
		lowStabilitySuffix := ""
		if m[6] == "" && m[8] == "" && m[9] == "" {
			lowStabilitySuffix = "-dev"
		}

		lowVersion, err := normalize(from, "")
		if err != nil {
			return nil, err
		}
		lowerBound := constraint{operator: ">=", version: lowVersion + lowStabilitySuffix}

		// Composer uses a variant of PHP's empty() here that doesn't treat "0" as empty
		if (m[12] != "" && m[13] != "") || m[15] != "" || m[17] != "" || m[18] != "" {
			highVersion, err := normalize(to, "")
			if err != nil {
				return nil, err
			}
			return []constraint{lowerBound, {operator: "<=", version: highVersion}}, nil
		}

		highMatch := []string{"", m[11], m[12], m[13], m[14]}

		// validate to version
		if _, err := normalize(to, ""); err != nil {
			return nil, err
		}

		position := 2
		if m[12] == "" {
			position = 1
		}
		highVersion, _ := manipulateVersionString(highMatch, position, 1, "0")

		return []constraint{lowerBound, {operator: "<", version: highVersion + "-dev"}}, nil
	}

	// Basic Comparators
	m := basicRegexp.FindStringSubmatch(c)
	if m == nil {
		return nil, fmt.Errorf("could not parse version constraint %s", original)
	}

	version, err := normalize(m[2], "")
	if err != nil {
		// recover from an invalid constraint like foobar-dev which should be dev-foobar
		// except if the constraint uses a known operator, in which case it must be a parse error
		if !strings.HasSuffix(m[2], "-dev") || !devRecoveryRegexp.MatchString(m[2]) {
			return nil, fmt.Errorf("could not parse version constraint %s: %w", c, err)
		}
		if version, err = normalize("dev-"+strings.TrimSuffix(m[2], "-dev"), ""); err != nil {
			return nil, fmt.Errorf("could not parse version constraint %s: %w", c, err)
		}
	}

	op := orDefault(m[1], "=")

	if op != "==" && op != "=" && stabilityModifier != "" && parseStability(version) == "stable" {
		version += "-" + stabilityModifier
	} else if op == "<" || op == ">=" {
		if !modifierSuffixRegexp.MatchString(m[2]) && !strings.HasPrefix(m[2], "dev-") {
			version += "-dev"
		}
	}

	return []constraint{{operator: operators[op], version: version}}, nil
}

// manipulateVersionString ports VersionParser::manipulateVersionString, which
// increments, decrements or simply pads a version number. matches holds the
// version parts at indexes 1 to 4 and position (1 to 4) is the part to change.
// It returns false on a carry overflow, where Composer returns null.
func manipulateVersionString(matches []string, position, increment int, pad string) (string, bool) {
	parts := make([]string, 5)
	copy(parts, matches)

	for i := 4; i > 0; i-- {
		if i > position {
			parts[i] = pad
		} else if i == position && increment != 0 {
			// PHP turns a string that is not a number into 0 here
			n, _ := strconv.Atoi(parts[i])
			n += increment
			// If parts[i] was 0, carry the decrement
			if n < 0 {
				parts[i] = pad
				position--

				// Return null on a carry overflow
				if i == 1 {
					return "", false
				}
			} else {
				parts[i] = strconv.Itoa(n)
			}
		}
	}

	return parts[1] + "." + parts[2] + "." + parts[3] + "." + parts[4], true
}

// optimizeConstraints ports MultiConstraint::optimizeConstraints for the OR
// groups: contiguous groups are collapsed into one.
//
//	[>= 1 < 2] || [>= 2 < 3] || [>= 3 < 4] => [>= 1 < 4]
func optimizeConstraints(groups [][]constraint) [][]constraint {
	if len(groups) < 2 {
		return groups
	}

	left := groups[0]
	var merged [][]constraint
	optimized := false
	for _, right := range groups[1:] {
		if len(left) == 2 && len(right) == 2 &&
			strings.HasPrefix(left[0].String(), ">=") &&
			strings.HasPrefix(left[1].String(), "<") &&
			strings.HasPrefix(right[0].String(), ">=") &&
			strings.HasPrefix(right[1].String(), "<") &&
			left[1].String()[2:] == right[0].String()[3:] {
			optimized = true
			left = []constraint{left[0], right[1]}
		} else {
			merged = append(merged, left)
			left = right
		}
	}
	if !optimized {
		return groups
	}
	return append(merged, left)
}

// check reports whether a normalized version matches the constraint, the way
// Constraint::matchSpecific does it for the provider "== version".
// Branches only match "==" and "!=" constraints.
func (c constraint) check(v string) bool {
	switch c.operator {
	case "":
		return true
	case "!=":
		return versionCompare(v, c.version, "!=", false)
	case "==":
		return versionCompare(c.version, v, "==", false)
	default:
		return versionCompare(v, c.version, c.operator, false)
	}
}

// String returns the constraint the way Composer prints it, e.g. ">= 1.0.0.0-dev".
func (c constraint) String() string {
	if c.matchAll() {
		return "*"
	}
	return c.operator + " " + c.version
}

// Check tests if a version satisfies the constraints, like Composer's
// Semver::satisfies.
func (cs Constraints) Check(v Version) bool {
	for _, group := range cs.constraints {
		if andCheck(v.normalized, group) {
			return true
		}
	}
	return false
}

func andCheck(v string, constraints []constraint) bool {
	for _, c := range constraints {
		if !c.check(v) {
			return false
		}
	}
	return true
}

// String returns the constraints as they were given.
func (cs Constraints) String() string {
	return cs.original
}

// composerString returns the parsed constraints the way Composer prints them,
// e.g. "[>= 1.0.0.0-dev < 2.0.0.0-dev]". The tests compare it with the
// output of composer/semver.
func (cs Constraints) composerString() string {
	groups := make([]string, len(cs.constraints))
	for i, group := range cs.constraints {
		groups[i] = groupString(group)
	}
	if len(groups) == 1 {
		return groups[0]
	}
	return "[" + strings.Join(groups, " || ") + "]"
}

func groupString(group []constraint) string {
	if len(group) == 1 {
		return group[0].String()
	}
	parts := make([]string, len(group))
	for i, c := range group {
		parts[i] = c.String()
	}
	return "[" + strings.Join(parts, " ") + "]"
}
