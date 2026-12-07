package composer

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The test cases in this file are taken from composer/semver 3.6.0:
// https://github.com/composer/semver/tree/3.6.0/tests
// Each table names the test and data provider it comes from.

// VersionParserTest::successfulNormalizedVersions
func TestNewVersion(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"none", "1.0.0", "1.0.0.0"},
		{"none/2", "1.2.3.4", "1.2.3.4"},
		{"parses state", "1.0.0RC1dev", "1.0.0.0-RC1-dev"},
		{"CI parsing", "1.0.0-rC15-dev", "1.0.0.0-RC15-dev"},
		{"delimiters", "1.0.0.RC.15-dev", "1.0.0.0-RC15-dev"},
		{"RC uppercase", "1.0.0-rc1", "1.0.0.0-RC1"},
		{"patch replace", "1.0.0.pl3-dev", "1.0.0.0-patch3-dev"},
		{"forces w.x.y.z", "1.0-dev", "1.0.0.0-dev"},
		{"forces w.x.y.z/2", "0", "0.0.0.0"},
		{"forces w.x.y.z/maximum major", "99999", "99999.0.0.0"},
		{"parses long", "10.4.13-beta", "10.4.13.0-beta"},
		{"parses long/2", "10.4.13beta2", "10.4.13.0-beta2"},
		{"parses long/semver", "10.4.13beta.2", "10.4.13.0-beta2"},
		{"parses long/semver2", "v1.13.11-beta.0", "1.13.11.0-beta0"},
		{"parses long/semver3", "1.13.11.0-beta0", "1.13.11.0-beta0"},
		{"expand shorthand", "10.4.13-b", "10.4.13.0-beta"},
		{"expand shorthand/2", "10.4.13-b5", "10.4.13.0-beta5"},
		{"strips leading v", "v1.0.0", "1.0.0.0"},
		{"parses dates y-m as classical", "2010.01", "2010.01.0.0"},
		{"parses dates w/ . as classical", "2010.01.02", "2010.01.02.0"},
		{"parses dates y.m.Y as classical", "2010.1.555", "2010.1.555.0"},
		{"parses dates y.m.Y/2 as classical", "2010.10.200", "2010.10.200.0"},
		{"parses CalVer YYYYMMDD (as MAJOR) versions", "20230131.0.0", "20230131.0.0"},
		{"parses CalVer YYYYMMDDhhmm (as MAJOR) versions", "202301310000.0.0", "202301310000.0.0"},
		{"strips v/datetime", "v20100102", "20100102"},
		{"parses dates no delimiter", "20100102", "20100102"},
		{"parses dates no delimiter/2", "20100102.0", "20100102.0"},
		{"parses dates no delimiter/3", "20100102.1.0", "20100102.1.0"},
		{"parses dates no delimiter/4", "20100102.0.3", "20100102.0.3"},
		{"parses dates no delimiter/earliest year", "100000", "100000"},
		{"parses dates w/ - and .", "2010-01-02-10-20-30.0.3", "2010.01.02.10.20.30.0.3"},
		{"parses dates w/ - and ./2", "2010-01-02-10-20-30.5", "2010.01.02.10.20.30.5"},
		{"parses dates w/ -", "2010-01-02", "2010.01.02"},
		{"parses dates w/ .", "2012.06.07", "2012.06.07.0"},
		{"parses numbers", "2010-01-02.5", "2010.01.02.5"},
		{"parses dates y.m.Y", "2010.1.555", "2010.1.555.0"},
		{"parses datetime", "20100102-203040", "20100102.203040"},
		{"parses date dev", "20100102.x-dev", "20100102.9999999.9999999.9999999-dev"},
		{"parses datetime dev", "20100102.203040.x-dev", "20100102.203040.9999999.9999999-dev"},
		{"parses dt+number", "20100102203040-10", "20100102203040.10"},
		{"parses dt+patch", "20100102-203040-p1", "20100102.203040-patch1"},
		{"parses dt Ym", "201903.0", "201903.0"},
		{"parses dt Ym dev", "201903.x-dev", "201903.9999999.9999999.9999999-dev"},
		{"parses dt Ym+patch", "201903.0-p2", "201903.0-patch2"},
		{"parses master", "dev-master", "dev-master"},
		{"parses master w/o dev", "master", "dev-master"},
		{"parses trunk", "dev-trunk", "dev-trunk"},
		{"parses branches", "1.x-dev", "1.9999999.9999999.9999999-dev"},
		{"parses arbitrary", "dev-feature-foo", "dev-feature-foo"},
		{"parses arbitrary/2", "DEV-FOOBAR", "dev-FOOBAR"},
		{"parses arbitrary/3", "dev-feature/foo", "dev-feature/foo"},
		{"parses arbitrary/4", "dev-feature+issue-1", "dev-feature+issue-1"},
		{"ignores aliases", "dev-master as 1.0.0", "dev-master"},
		{"ignores aliases/2", "dev-load-varnish-only-when-used as ^2.0", "dev-load-varnish-only-when-used"},
		{"ignores aliases/3", "dev-load-varnish-only-when-used@dev as ^2.0@dev", "dev-load-varnish-only-when-used"},
		{"ignores stability", "1.0.0+foo@dev", "1.0.0.0"},
		{"ignores stability/2", "dev-load-varnish-only-when-used@stable", "dev-load-varnish-only-when-used"},
		{"semver metadata/2", "1.0.0-beta.5+foo", "1.0.0.0-beta5"},
		{"semver metadata/3", "1.0.0+foo", "1.0.0.0"},
		{"semver metadata/4", "1.0.0-alpha.3.1+foo", "1.0.0.0-alpha3.1"},
		{"semver metadata/5", "1.0.0-alpha2.1+foo", "1.0.0.0-alpha2.1"},
		{"semver metadata/6", "1.0.0-alpha-2.1-3+foo", "1.0.0.0-alpha2.1-3"},
		// 'semver metadata/7' and 'semver metadata/8' are commented out in Composer
		// ("not supported for BC") and are covered by TestNewVersion_Fails below.
		{"metadata w/ alias", "1.0.0+foo as 2.0", "1.0.0.0"},
		{"keep zero-padding", "00.01.03.04", "00.01.03.04"},
		{"keep zero-padding/2", "000.001.003.004", "000.001.003.004"},
		{"keep zero-padding/3", "0.000.103.204", "0.000.103.204"},
		{"keep zero-padding/4", "0700", "0700.0.0.0"},
		{"keep zero-padding/5", "041.x-dev", "041.9999999.9999999.9999999-dev"},
		{"keep zero-padding/6", "dev-041.003", "dev-041.003"},
		{"dev with mad name", "dev-1.0.0-dev<1.0.5-dev", "dev-1.0.0-dev<1.0.5-dev"},
		{"dev prefix with spaces", "dev-foo bar", "dev-foo bar"},
		{"space padding", " 1.0.0", "1.0.0.0"},
		{"space padding/2", "1.0.0 ", "1.0.0.0"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v, err := NewVersion(tt.input)
			require.NoError(t, err)
			assert.Equal(t, tt.want, v.Normalized())
			assert.Equal(t, tt.input, v.String())
		})
	}
}

// VersionParserTest::failingNormalizedVersions, plus the versions rejected in
// the table of https://github.com/aquasecurity/trivy/issues/11630
func TestNewVersion_Fails(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{"empty ", ""},
		{"invalid chars", "a"},
		{"invalid type", "1.0.0-meh"},
		{"too many bits", "1.0.0.0.0"},
		{"non-dev arbitrary", "feature-foo"},
		{"metadata w/ space", "1.0.0+foo bar"},
		{"maven style release", "1.0.1-SNAPSHOT"},
		{"dev with less than", "1.0.0<1.0.5-dev"},
		{"dev with less than/2", "1.0.0-dev<1.0.5-dev"},
		{"dev suffix with spaces", "foo bar-dev"},
		{"any with spaces", "1.0 .2"},
		{"no version, no alias", " as "},
		{"no version, only alias", " as 1.2"},
		{"just an operator", "^"},
		{"just an operator/2", "^8 || ^"},
		{"just an operator/3", "~"},
		{"just an operator/4", "~1 ~"},
		{"constraint", "~1"},
		{"constraint/2", "^1"},
		{"constraint/3", "1.*"},
		{"date versions with 4 bits", "20100102.0.3.4"},
		{"date versions with 4 bits/earliest year", "100000.0.0.0"},
		{"invalid CalVer (as MAJOR) versions/YYYYMMD", "2023013.0.0"},
		{"invalid CalVer (as MAJOR) versions/YYYYMMDDh", "202301311.0.0"},
		{"invalid CalVer (as MAJOR) versions/YYYYMMDDhhm", "20230131000.0.0"},
		{"invalid CalVer (as MAJOR) versions/YYYYMMDDhhmmX", "2023013100000.0.0"},

		// commented out in successfulNormalizedVersions: "not supported for BC"
		{"semver metadata/7", "1.0.0-0.3.7"},
		{"semver metadata/8", "1.0.0-x.7.z.92"},

		// trivy#11630
		{"trivy#11630 1.0.0-x", "1.0.0-x"},
		{"trivy#11630 6.0.0-GM", "6.0.0-GM"},
		{"trivy#11630 1.0.0-foo", "1.0.0-foo"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewVersion(tt.input)
			assert.Error(t, err)
		})
	}
}

// VersionParserTest::isValidVersions
func TestNewVersion_IsValid(t *testing.T) {
	tests := []struct {
		input string
		want  bool
	}{
		{"0.x-dev", true},
		{"dev-develop", true},
		{"1.0.2", true},
		{"1.0.2.5", true},
		{"1.0.2.5.5", false},
		{"foo", false},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			_, err := NewVersion(tt.input)
			assert.Equal(t, tt.want, err == nil)
		})
	}
}

// VersionParserTest::testNormalizeFailsAndReportsAliasIssue with
// failingNormalizedVersionsWithBadAlias, and
// VersionParserTest::testNormalizeFailsAndReportsAliaseeIssue with
// failingNormalizedVersionsWithBadAliasee.
// Composer's messages start with a capital letter, Go's errors don't.
func TestNormalize_AliasErrors(t *testing.T) {
	badAlias := []struct {
		name      string
		fullInput string
		source    string
		alias     string
	}{
		{"Alias and caret", "1.0.0+foo as ^2.0", "1.0.0+foo", "^2.0"},
		{"Alias and tilde", "1.0.0+foo as  ~2.0", "1.0.0+foo", "~2.0"},
		{"Alias and greater than", "1.0.0+foo  as >2.0", "1.0.0+foo", ">2.0"},
		{"Alias and less than", "1.0.0+foo as <2.0", "1.0.0+foo", "<2.0"},
		{"Bad alias with stability", "1.0.0+foo@dev as <2.0@dev", "1.0.0+foo@dev", "<2.0@dev"},
	}
	for _, tt := range badAlias {
		t.Run("bad alias/"+tt.name, func(t *testing.T) {
			_, err := normalize(tt.source, tt.fullInput)
			require.NoError(t, err)

			_, err = normalize(tt.alias, tt.fullInput)
			assert.EqualError(t, err, `invalid version string "`+tt.alias+`" in "`+tt.fullInput+`", the alias must be an exact version`)
		})
	}

	badAliasee := []struct {
		name      string
		fullInput string
		source    string
		alias     string
	}{
		{"Alias and caret", "^2.0 as 1.0.0+foo", "^2.0", "1.0.0+foo"},
		{"Alias and tilde", "~2.0 as  1.0.0+foo", "~2.0", "1.0.0+foo"},
		{"Alias and greater than", ">2.0  as 1.0.0+foo", ">2.0", "1.0.0+foo"},
		{"Alias and less than", "<2.0 as 1.0.0+foo", "<2.0", "1.0.0+foo"},
		{"Bad aliasee with stability", "<2.0@dev as 1.2.3@dev", "<2.0@dev", "1.2.3@dev"},
	}
	for _, tt := range badAliasee {
		t.Run("bad aliasee/"+tt.name, func(t *testing.T) {
			_, err := normalize(tt.source, tt.fullInput)
			assert.EqualError(t, err, `invalid version string "`+tt.source+`" in "`+tt.fullInput+`", the alias source must be an exact version, if it is a branch name you should prefix it with dev-`)

			_, err = normalize(tt.alias, tt.fullInput)
			require.NoError(t, err)
		})
	}
}

// VersionParserTest::successfulNormalizedBranches
func TestNormalizeBranch(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"parses x", "v1.x", "1.9999999.9999999.9999999-dev"},
		{"parses *", "v1.*", "1.9999999.9999999.9999999-dev"},
		{"parses digits", "v1.0", "1.0.9999999.9999999-dev"},
		{"parses digits/2", "2.0", "2.0.9999999.9999999-dev"},
		{"parses long x", "v1.0.x", "1.0.9999999.9999999-dev"},
		{"parses long *", "v1.0.3.*", "1.0.3.9999999-dev"},
		{"parses long digits", "v2.4.0", "2.4.0.9999999-dev"},
		{"parses long digits/2", "2.4.4", "2.4.4.9999999-dev"},
		{"parses master", "master", "dev-master"},
		{"parses trunk", "trunk", "dev-trunk"},
		{"parses arbitrary", "feature-a", "dev-feature-a"},
		{"parses arbitrary/2", "FOOBAR", "dev-FOOBAR"},
		{"parses arbitrary/3", "feature+issue-1", "dev-feature+issue-1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, normalizeBranch(tt.input))
		})
	}
}

// VersionParserTest::stabilityProvider
func TestParseStability(t *testing.T) {
	tests := []struct {
		want    string
		version string
	}{
		{"stable", "1"},
		{"stable", "1.0"},
		{"stable", "3.2.1"},
		{"stable", "v3.2.1"},
		{"dev", "v2.0.x-dev"},
		{"dev", "v2.0.x-dev#abc123"},
		{"dev", "v2.0.x-dev#trunk/@123"},
		{"RC", "3.0-RC2"},
		{"dev", "dev-master"},
		{"dev", "3.1.2-dev"},
		{"dev", "dev-feature+issue-1"},
		{"stable", "3.1.2-p1"},
		{"stable", "3.1.2-pl2"},
		{"stable", "3.1.2-patch"},
		{"alpha", "3.1.2-alpha5"},
		{"beta", "3.1.2-beta"},
		{"beta", "2.0B1"},
		{"alpha", "1.2.0a1"},
		{"alpha", "1.2_a1"},
		{"RC", "2.0.0rc1"},
		{"alpha", "1.0.0-alpha11+cs-1.1.0"},
		{"dev", "1-2_dev"},
	}
	for _, tt := range tests {
		t.Run(tt.version, func(t *testing.T) {
			assert.Equal(t, tt.want, parseStability(tt.version))
		})
	}
}

// Comparator tests run on normalized versions, like Composer's Semver::sort
// does. ComparatorTest passes the strings to Comparator as they are, and
// version_compare gives the same answer for them as for their normalized form.

// ComparatorTest::greaterThanProvider, greaterThanOrEqualToProvider,
// lessThanProvider, lessThanOrEqualToProvider, equalToProvider and
// notEqualToProvider
func TestVersion_Comparator(t *testing.T) {
	tests := []struct {
		provider string
		version1 string
		version2 string
		want     bool
	}{
		{"greaterThanProvider", "1.25.0", "1.24.0", true},
		{"greaterThanProvider", "1.25.0", "1.25.0", false},
		{"greaterThanProvider", "1.25.0", "1.26.0", false},
		{"greaterThanProvider", "1.26.0", "dev-foo", true},
		{"greaterThanProvider", "dev-foo", "dev-master", false},
		{"greaterThanProvider", "dev-foo", "dev-bar", false},

		{"greaterThanOrEqualToProvider", "1.25.0", "1.24.0", true},
		{"greaterThanOrEqualToProvider", "1.25.0", "1.25.0", true},
		{"greaterThanOrEqualToProvider", "1.25.0", "1.26.0", false},

		{"lessThanProvider", "1.25.0", "1.24.0", false},
		{"lessThanProvider", "1.25.0", "1.25.0", false},
		{"lessThanProvider", "1.25.0", "1.26.0", true},
		{"lessThanProvider", "1.0.0", "1.2-dev", true},
		{"lessThanProvider", "dev-foo", "1.26.0", true},
		{"lessThanProvider", "dev-foo", "dev-master", false},
		{"lessThanProvider", "dev-foo", "dev-bar", false},

		{"lessThanOrEqualToProvider", "1.25.0", "1.24.0", false},
		{"lessThanOrEqualToProvider", "1.25.0", "1.25.0", true},
		{"lessThanOrEqualToProvider", "1.25.0", "1.26.0", true},

		{"equalToProvider", "1.25.0", "1.24.0", false},
		{"equalToProvider", "1.25.0", "1.25.0", true},
		{"equalToProvider", "1.25.0", "1.26.0", false},
		{"equalToProvider", "dev-foo", "1.26.0", false},
		{"equalToProvider", "dev-foo", "dev-master", false},
		{"equalToProvider", "dev-foo", "dev-bar", false},

		{"notEqualToProvider", "1.25.0", "1.24.0", true},
		{"notEqualToProvider", "1.25.0", "1.25.0", false},
		{"notEqualToProvider", "1.25.0", "1.26.0", true},
	}
	for _, tt := range tests {
		t.Run(tt.provider+"/"+tt.version1+" "+tt.version2, func(t *testing.T) {
			v1, err := NewVersion(tt.version1)
			require.NoError(t, err)
			v2, err := NewVersion(tt.version2)
			require.NoError(t, err)

			var got bool
			switch tt.provider {
			case "greaterThanProvider":
				got = v1.GreaterThan(v2)
			case "greaterThanOrEqualToProvider":
				got = v1.GreaterThanOrEqual(v2)
			case "lessThanProvider":
				got = v1.LessThan(v2)
			case "lessThanOrEqualToProvider":
				got = v1.LessThanOrEqual(v2)
			case "equalToProvider":
				got = v1.Equal(v2)
			case "notEqualToProvider":
				got = !v1.Equal(v2)
			}
			assert.Equal(t, tt.want, got)
		})
	}
}

// ComparatorTest::compareProvider
func TestVersion_CompareProvider(t *testing.T) {
	tests := []struct {
		version1 string
		operator string
		version2 string
		want     bool
	}{
		{"1.25.0", ">", "1.24.0", true},
		{"1.25.0", ">", "1.25.0", false},
		{"1.25.0", ">", "1.26.0", false},

		{"1.25.0", ">=", "1.24.0", true},
		{"1.25.0", ">=", "1.25.0", true},
		{"1.25.0", ">=", "1.26.0", false},

		{"1.25.0", "<", "1.24.0", false},
		{"1.25.0", "<", "1.25.0", false},
		{"1.25.0", "<", "1.26.0", true},
		{"1.25.0-beta2.1", "<", "1.25.0-b.3", true},
		{"1.25.0-b2.1", "<", "1.25.0beta.3", true},
		{"1.25.0-b-2.1", "<", "1.25.0-rc", true},

		{"1.25.0", "<=", "1.24.0", false},
		{"1.25.0", "<=", "1.25.0", true},
		{"1.25.0", "<=", "1.26.0", true},

		{"1.25.0", "==", "1.24.0", false},
		{"1.25.0", "==", "1.25.0", true},
		{"1.25.0", "==", "1.26.0", false},
		{"1.25.0-beta2.1", "==", "1.25.0-b.2.1", true},
		{"1.25.0beta2.1", "==", "1.25.0-b2.1", true},

		{"1.25.0", "=", "1.24.0", false},
		{"1.25.0", "=", "1.25.0", true},
		{"1.25.0", "=", "1.26.0", false},

		{"1.25.0", "!=", "1.24.0", true},
		{"1.25.0", "!=", "1.25.0", false},
		{"1.25.0", "!=", "1.26.0", true},

		{"1.25.0", "<>", "1.24.0", true},
		{"1.25.0", "<>", "1.25.0", false},
		{"1.25.0", "<>", "1.26.0", true},
	}
	for _, tt := range tests {
		t.Run(tt.version1+" "+tt.operator+" "+tt.version2, func(t *testing.T) {
			// Comparator::compare on the strings as they are
			assert.Equal(t, tt.want, compareVersions(Version{normalized: tt.version1}, operators[tt.operator], Version{normalized: tt.version2}))

			// and on the parsed versions
			v1, err := NewVersion(tt.version1)
			require.NoError(t, err)
			v2, err := NewVersion(tt.version2)
			require.NoError(t, err)
			assert.Equal(t, tt.want, compareVersions(v1, operators[tt.operator], v2))
		})
	}
}

// ConstraintTest::testComparableBranches: with branches made comparable,
// "dev-foo" is lower than "0.12" and not higher.
func TestVersion_ComparableBranches(t *testing.T) {
	v, err := NewVersion("dev-foo")
	require.NoError(t, err)
	o, err := NewVersion("0.12")
	require.NoError(t, err)

	assert.False(t, v.GreaterThan(o))
	assert.True(t, v.LessThan(o))
}

// The pairs of the table "Same pairs compared by both" in
// https://github.com/aquasecurity/trivy/issues/11630, as answered by
// composer/semver 3.6.0 (VersionParser::normalize + version_compare).
func TestVersion_Compare(t *testing.T) {
	tests := []struct {
		a    string
		b    string
		want int
	}{
		{"2.4.6-p1", "2.4.6", 1},
		{"2.4.6-pl1", "2.4.6", 1},
		{"2.4.6p1", "2.4.6", 1},
		{"2.4.6-patch1", "2.4.6-p1", 0},
		{"2.4.6-p10", "2.4.6-p8", 1},
		{"2.0.0-RC1", "2.0.0-beta1", 1},
		{"2.0.0-rc1", "2.0.0-RC1", 0},
		{"2.0.0-beta10", "2.0.0-beta2", 1},
		{"2.0.0-alpha1", "2.0.0-a1", 0},
		{"2.0.0-dev", "2.0.0-alpha1", -1},
		{"1.0.0-alpha.1", "1.0.0-alpha1", 0},
		{"1.0.0-stable", "1.0.0", 0},
		{"V0.7.5", "0.7.5", 0},
		{"2.10.RC1", "2.10.0", -1},
		{"v7.0.0_rc1", "7.0.0", -1},
		{"6.0.0.alpha.1", "6.0.0", -1},
		{"2.4.6-p1", "2.4.7-beta1", -1},
		{"2.0.0-b1", "2.0.0-alpha1", 1},
		{"2.0.0-RC", "2.0.0-RC1", -1},
		{"1.0.0-alpha.2", "1.0.0-alpha.10", -1},
		{"1.0", "1.0.0", 0},
		{"1.0.0.0", "1.0.0", 0},
		{"1.2.3.4", "1.2.3", 1},
		{"v1.0.0", "1.0.0", 0},
		{"1.0.0+build1", "1.0.0", 0},
		{"20100102", "1.0.0", 1},
	}
	for _, tt := range tests {
		t.Run(tt.a+" vs "+tt.b, func(t *testing.T) {
			a, err := NewVersion(tt.a)
			require.NoError(t, err)
			b, err := NewVersion(tt.b)
			require.NoError(t, err)

			assert.Equal(t, tt.want, a.Compare(b))
			assert.Equal(t, -tt.want, b.Compare(a))
			assert.Equal(t, tt.want == 0, a.Equal(b))
			assert.Equal(t, tt.want < 0, a.LessThan(b))
			assert.Equal(t, tt.want > 0, a.GreaterThan(b))
			assert.Equal(t, tt.want <= 0, a.LessThanOrEqual(b))
			assert.Equal(t, tt.want >= 0, a.GreaterThanOrEqual(b))
		})
	}
}
