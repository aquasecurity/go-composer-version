package composer

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The test cases in this file are taken from composer/semver 3.6.0:
// https://github.com/composer/semver/tree/3.6.0/tests
// Each table names the test and data provider it comes from.
//
// Composer prints a parsed constraint with __toString, e.g. "[>= 1.0.0.0-dev < 2.0.0.0-dev]",
// and its tests compare that string. composerString prints the parsed
// constraints the same way.

func assertParsed(t *testing.T, input, want string) {
	t.Helper()
	c, err := NewConstraints(input)
	require.NoError(t, err)
	assert.Equal(t, want, c.composerString())
	assert.Equal(t, input, c.String())
}

// VersionParserTest::simpleConstraints
func TestNewConstraints_Simple(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"match any", "*", "*"},
		{"match any/v", "v*", ">= 0.0.0.0-dev"},
		{"match any/2", "*.*", ">= 0.0.0.0-dev"},
		{"match any/2v", "v*.*", ">= 0.0.0.0-dev"},
		{"match any/3", "*.x.*", ">= 0.0.0.0-dev"},
		{"match any/4", "x.X.x.*", ">= 0.0.0.0-dev"},
		{"not equal", "<>1.0.0", "!= 1.0.0.0"},
		{"not equal/2", "!=1.0.0", "!= 1.0.0.0"},
		{"greater than", ">1.0.0", "> 1.0.0.0"},
		{"lesser than", "<1.2.3.4", "< 1.2.3.4-dev"},
		{"less/eq than", "<=1.2.3", "<= 1.2.3.0"},
		{"great/eq than", ">=1.2.3", ">= 1.2.3.0-dev"},
		{"equals", "=1.2.3", "== 1.2.3.0"},
		{"double equals", "==1.2.3", "== 1.2.3.0"},
		{"no op means eq", "1.2.3", "== 1.2.3.0"},
		{"completes version", "=1.0", "== 1.0.0.0"},
		{"shorthand beta", "1.2.3b5", "== 1.2.3.0-beta5"},
		{"shorthand alpha", "1.2.3a1", "== 1.2.3.0-alpha1"},
		{"shorthand patch", "1.2.3p1234", "== 1.2.3.0-patch1234"},
		{"shorthand patch/2", "1.2.3pl1234", "== 1.2.3.0-patch1234"},
		{"accepts spaces", ">= 1.2.3", ">= 1.2.3.0-dev"},
		{"accepts spaces/2", "< 1.2.3", "< 1.2.3.0-dev"},
		{"accepts spaces/3", "> 1.2.3", "> 1.2.3.0"},
		{"accepts master", ">=dev-master", ">= dev-master"},
		{"accepts master/2", "dev-master", "== dev-master"},
		{"accepts arbitrary", "dev-feature-a", "== dev-feature-a"},
		{"regression #550", "dev-some-fix", "== dev-some-fix"},
		{"regression #935", "dev-CAPS", "== dev-CAPS"},
		{"ignores aliases", "dev-master as 1.0.0", "== dev-master"},
		{"lesser than override", "<1.2.3.4-stable", "< 1.2.3.4"},
		{"great/eq than override", ">=1.2.3.4-stable", ">= 1.2.3.4"},
		{"lesser than with stability", "<1.2.3-beta1", "< 1.2.3.0-beta1"},
		{"great/eq than with stability", ">=1.2.3-alpha1", ">= 1.2.3.0-alpha1"},
		{"lesser than with RC", "<1.2.3-RC1", "< 1.2.3.0-RC1"},
		{"great/eq than with RC", ">=1.2.3-RC1", ">= 1.2.3.0-RC1"},
		{"great/eq than with lowercase rc", ">=1.2.3-rc1", ">= 1.2.3.0-RC1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertParsed(t, tt.input, tt.want)
		})
	}
}

// VersionParserTest::wildcardConstraints, tildeConstraints, caretConstraints
// and hyphenConstraints
func TestNewConstraints_Ranges(t *testing.T) {
	tests := []struct {
		provider string
		input    string
		want     string
	}{
		{"wildcardConstraints", "v2.*", "[>= 2.0.0.0-dev < 3.0.0.0-dev]"},
		{"wildcardConstraints", "2.*.*", "[>= 2.0.0.0-dev < 3.0.0.0-dev]"},
		{"wildcardConstraints", "20.*", "[>= 20.0.0.0-dev < 21.0.0.0-dev]"},
		{"wildcardConstraints", "20.*.*", "[>= 20.0.0.0-dev < 21.0.0.0-dev]"},
		{"wildcardConstraints", "2.0.*", "[>= 2.0.0.0-dev < 2.1.0.0-dev]"},
		{"wildcardConstraints", "2.x", "[>= 2.0.0.0-dev < 3.0.0.0-dev]"},
		{"wildcardConstraints", "2.x.x", "[>= 2.0.0.0-dev < 3.0.0.0-dev]"},
		{"wildcardConstraints", "2.2.x", "[>= 2.2.0.0-dev < 2.3.0.0-dev]"},
		{"wildcardConstraints", "2.10.X", "[>= 2.10.0.0-dev < 2.11.0.0-dev]"},
		{"wildcardConstraints", "2.1.3.*", "[>= 2.1.3.0-dev < 2.1.4.0-dev]"},
		{"wildcardConstraints", "0.*", "< 1.0.0.0-dev"},
		{"wildcardConstraints", "0.*.*", "< 1.0.0.0-dev"},
		{"wildcardConstraints", "0.x", "< 1.0.0.0-dev"},
		{"wildcardConstraints", "0.x.x", "< 1.0.0.0-dev"},

		{"tildeConstraints", "~v1", "[>= 1.0.0.0-dev < 2.0.0.0-dev]"},
		{"tildeConstraints", "~1.0", "[>= 1.0.0.0-dev < 2.0.0.0-dev]"},
		{"tildeConstraints", "~1.0.0", "[>= 1.0.0.0-dev < 1.1.0.0-dev]"},
		{"tildeConstraints", "~1.2", "[>= 1.2.0.0-dev < 2.0.0.0-dev]"},
		{"tildeConstraints", "~1.2.3", "[>= 1.2.3.0-dev < 1.3.0.0-dev]"},
		{"tildeConstraints", "~1.2.3.4", "[>= 1.2.3.4-dev < 1.2.4.0-dev]"},
		{"tildeConstraints", "~1.2-beta", "[>= 1.2.0.0-beta < 2.0.0.0-dev]"},
		{"tildeConstraints", "~1.2-b2", "[>= 1.2.0.0-beta2 < 2.0.0.0-dev]"},
		{"tildeConstraints", "~1.2-BETA2", "[>= 1.2.0.0-beta2 < 2.0.0.0-dev]"},
		{"tildeConstraints", "~1.2.2-dev", "[>= 1.2.2.0-dev < 1.3.0.0-dev]"},
		{"tildeConstraints", "~1.2.2-stable", "[>= 1.2.2.0 < 1.3.0.0-dev]"},
		{"tildeConstraints", "~201903.0", "[>= 201903.0-dev < 201904.0.0.0-dev]"},
		{"tildeConstraints", "~201903.0-beta", "[>= 201903.0-beta < 201904.0.0.0-dev]"},
		{"tildeConstraints", "~201903.0-stable", "[>= 201903.0 < 201904.0.0.0-dev]"},
		{"tildeConstraints", "~201903.205830.1-stable", "[>= 201903.205830.1 < 201903.205831.0.0-dev]"},
		{"tildeConstraints", "~2.x-dev", "[>= 2.9999999.9999999.9999999-dev < 3.0.0.0-dev]"},
		{"tildeConstraints", "~2.0.x-dev", "[>= 2.0.9999999.9999999-dev < 2.1.0.0-dev]"},
		{"tildeConstraints", "~2.0.3.x-dev", "[>= 2.0.3.9999999-dev < 2.0.4.0-dev]"},
		{"tildeConstraints", "~0.x-dev", "[>= 0.9999999.9999999.9999999-dev < 1.0.0.0-dev]"},

		{"caretConstraints", "^v1", "[>= 1.0.0.0-dev < 2.0.0.0-dev]"},
		{"caretConstraints", "^0", "[>= 0.0.0.0-dev < 1.0.0.0-dev]"},
		{"caretConstraints", "^0.0", "[>= 0.0.0.0-dev < 0.1.0.0-dev]"},
		{"caretConstraints", "^1.2", "[>= 1.2.0.0-dev < 2.0.0.0-dev]"},
		{"caretConstraints", "^1.2.3-beta.2", "[>= 1.2.3.0-beta2 < 2.0.0.0-dev]"},
		{"caretConstraints", "^1.2.3.4", "[>= 1.2.3.4-dev < 2.0.0.0-dev]"},
		{"caretConstraints", "^1.2.3", "[>= 1.2.3.0-dev < 2.0.0.0-dev]"},
		{"caretConstraints", "^0.2.3", "[>= 0.2.3.0-dev < 0.3.0.0-dev]"},
		{"caretConstraints", "^0.2", "[>= 0.2.0.0-dev < 0.3.0.0-dev]"},
		{"caretConstraints", "^0.2.0", "[>= 0.2.0.0-dev < 0.3.0.0-dev]"},
		{"caretConstraints", "^0.0.3", "[>= 0.0.3.0-dev < 0.0.4.0-dev]"},
		{"caretConstraints", "^0.0.3-alpha", "[>= 0.0.3.0-alpha < 0.0.4.0-dev]"},
		{"caretConstraints", "^0.0.3-dev", "[>= 0.0.3.0-dev < 0.0.4.0-dev]"},
		{"caretConstraints", "^0.0.3-stable", "[>= 0.0.3.0 < 0.0.4.0-dev]"},
		{"caretConstraints", "^201903.0", "[>= 201903.0-dev < 201904.0.0.0-dev]"},
		{"caretConstraints", "^201903.0-beta", "[>= 201903.0-beta < 201904.0.0.0-dev]"},
		{"caretConstraints", "^201903.205830.1-stable", "[>= 201903.205830.1 < 201904.0.0.0-dev]"},
		{"caretConstraints", "^2.x-dev", "[>= 2.9999999.9999999.9999999-dev < 3.0.0.0-dev]"},
		{"caretConstraints", "^2.0.*-dev", "[>= 2.0.9999999.9999999-dev < 3.0.0.0-dev]"},
		{"caretConstraints", "^2.0.x-dev", "[>= 2.0.9999999.9999999-dev < 3.0.0.0-dev]"},
		{"caretConstraints", "^2.0.3.x-dev", "[>= 2.0.3.9999999-dev < 3.0.0.0-dev]"},
		{"caretConstraints", "^0.x-dev", "[>= 0.9999999.9999999.9999999-dev < 1.0.0.0-dev]"},

		{"hyphenConstraints", "v1 - v2", "[>= 1.0.0.0-dev < 3.0.0.0-dev]"},
		{"hyphenConstraints", "1.2.3 - 2.3.4.5", "[>= 1.2.3.0-dev <= 2.3.4.5]"},
		{"hyphenConstraints", "1.2-beta - 2.3", "[>= 1.2.0.0-beta < 2.4.0.0-dev]"},
		{"hyphenConstraints", "1.2-beta - 2.3-dev", "[>= 1.2.0.0-beta <= 2.3.0.0-dev]"},
		{"hyphenConstraints", "1.2-RC - 2.3.1", "[>= 1.2.0.0-RC <= 2.3.1.0]"},
		{"hyphenConstraints", "1.2.3-alpha - 2.3-RC", "[>= 1.2.3.0-alpha <= 2.3.0.0-RC]"},
		{"hyphenConstraints", "1 - 2.0", "[>= 1.0.0.0-dev < 2.1.0.0-dev]"},
		{"hyphenConstraints", "1 - 2.1", "[>= 1.0.0.0-dev < 2.2.0.0-dev]"},
		{"hyphenConstraints", "1.2 - 2.1.0", "[>= 1.2.0.0-dev <= 2.1.0.0]"},
		{"hyphenConstraints", "1.3 - 2.1.3", "[>= 1.3.0.0-dev <= 2.1.3.0]"},
		{"hyphenConstraints", "2.0.3.x-dev - 3.0.3.x-dev", "[>= 2.0.3.9999999-dev <= 3.0.3.9999999-dev]"},
		{"hyphenConstraints", "2.0.x-dev - 3.0.x-dev", "[>= 2.0.9999999.9999999-dev <= 3.0.9999999.9999999-dev]"},
		{"hyphenConstraints", "2.x-dev - 3.x-dev", "[>= 2.9999999.9999999.9999999-dev <= 3.9999999.9999999.9999999-dev]"},
		{"hyphenConstraints", "0.x-dev - 1.x-dev", "[>= 0.9999999.9999999.9999999-dev <= 1.9999999.9999999.9999999-dev]"},
	}
	for _, tt := range tests {
		t.Run(tt.provider+"/"+tt.input, func(t *testing.T) {
			assertParsed(t, tt.input, tt.want)
		})
	}
}

// VersionParserTest::constraintProvider
func TestNewConstraints_ConstraintProvider(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		// numeric branch
		{"3.x-dev", "== 3.9999999.9999999.9999999-dev"},
		{"3-dev", "== 3.0.0.0-dev"},
		// non-numeric branches
		{"dev-3.x", "== dev-3.x"},
		{"xsd2php-dev", "== dev-xsd2php"},
		{"3.next-dev", "== dev-3.next"},
		{"foobar-dev", "== dev-foobar"},
		{"dev-xsd2php", "== dev-xsd2php"},
		{"dev-3.next", "== dev-3.next"},
		{"dev-foobar", "== dev-foobar"},
		{"dev-1.0.0-dev<1.0.5-dev", "== dev-1.0.0-dev<1.0.5-dev"},
		{"dev-1.0.0-dev<1.0.5", "== dev-1.0.0-dev<1.0.5"},
		{"foobar-dev as 2.1.0", "== dev-foobar"},
		{"foobar-dev as 2.1.0 || 3.5", "[== dev-foobar || == 3.5.0.0]"},
		{"foobar-dev as 2.1.0 || 3.5 as 1.5", "[== dev-foobar || == 3.5.0.0]"},
		{"2.1.0 - 2.3-dev", "[>= 2.1.0.0-dev <= 2.3.0.0-dev]"},
		{"1.0 - 2.0.x-dev", "[>= 1.0.0.0-dev <= 2.0.9999999.9999999-dev]"},

		// borked typo constraints but so common historically that we gotta keep them working
		{"^1.", "[>= 1.0.0.0-dev < 2.0.0.0-dev]"},
		{"~1.", "[>= 1.0.0.0-dev < 2.0.0.0-dev]"},
		{"1.2.", "== 1.2.0.0"},
		{"1.2..dev", "== 1.2.0.0-dev"},
		{"1.2-.dev", "== 1.2.0.0-dev"},
		{"1.2_-dev", "== 1.2.0.0-dev"},

		// complex constraints
		{"~2.5.9|~2.6,>=2.6.2", "[[>= 2.5.9.0-dev < 2.6.0.0-dev] || [>= 2.6.0.0-dev < 3.0.0.0-dev >= 2.6.2.0-dev]]"},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			assertParsed(t, tt.input, tt.want)
		})
	}
}

// VersionParserTest::testParseConstraintsMulti with multiConstraintProvider,
// and VersionParserTest::testParseConstraintsMultiDisjunctiveHasPrioOverConjuctive
// with multiConstraintProvider2
func TestNewConstraints_Multi(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		// multiConstraintProvider
		{">2.0,<=3.0", "[> 2.0.0.0 <= 3.0.0.0]"},
		{">2.0 <=3.0", "[> 2.0.0.0 <= 3.0.0.0]"},
		{">2.0  <=3.0", "[> 2.0.0.0 <= 3.0.0.0]"},
		{">2.0, <=3.0", "[> 2.0.0.0 <= 3.0.0.0]"},
		{">2.0 ,<=3.0", "[> 2.0.0.0 <= 3.0.0.0]"},
		{">2.0 , <=3.0", "[> 2.0.0.0 <= 3.0.0.0]"},
		{">2.0   , <=3.0", "[> 2.0.0.0 <= 3.0.0.0]"},
		{"> 2.0   <=  3.0", "[> 2.0.0.0 <= 3.0.0.0]"},
		{"> 2.0  ,  <=  3.0", "[> 2.0.0.0 <= 3.0.0.0]"},
		{"  > 2.0  ,  <=  3.0 ", "[> 2.0.0.0 <= 3.0.0.0]"},

		// multiConstraintProvider2
		{">2.0,<2.0.5 | >2.0.6", "[[> 2.0.0.0 < 2.0.5.0-dev] || > 2.0.6.0]"},
		{">2.0,<2.0.5 || >2.0.6", "[[> 2.0.0.0 < 2.0.5.0-dev] || > 2.0.6.0]"},
		{"> 2.0 , <2.0.5 | >  2.0.6", "[[> 2.0.0.0 < 2.0.5.0-dev] || > 2.0.6.0]"},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			assertParsed(t, tt.input, tt.want)
		})
	}
}

// The single tests of VersionParserTest that parse constraints
func TestNewConstraints_VersionParserTest(t *testing.T) {
	tests := []struct {
		test  string
		input string
		want  string
	}{
		{"testParseConstraintsIgnoresStabilityFlag", "1.0@dev", "== 1.0.0.0"},
		{"testParseConstraintsIgnoresStabilityFlag", ">=1.0@beta", ">= 1.0.0.0-beta"},
		{"testParseConstraintsIgnoresStabilityFlag", "dev-load-varnish-only-when-used as ^2.0@dev", "== dev-load-varnish-only-when-used"},
		{"testParseConstraintsIgnoresStabilityFlag", "dev-load-varnish-only-when-used@dev as ^2.0@dev", "== dev-load-varnish-only-when-used"},
		{"testParseConstraintsIgnoresReferenceOnDevVersion", "1.0.x-dev#abcd123", "== 1.0.9999999.9999999-dev"},
		{"testParseConstraintsIgnoresReferenceOnDevVersion", "1.0.x-dev#trunk/@123", "== 1.0.9999999.9999999-dev"},
		{"testParseConstraintsMultiWithStabilitySuffix", ">=1.1.0-alpha4,<1.2.x-dev", "[>= 1.1.0.0-alpha4 < 1.2.9999999.9999999-dev]"},
		{"testParseConstraintsMultiWithStabilitySuffix", ">=1.1.0-alpha4,<1.2-beta2", "[>= 1.1.0.0-alpha4 < 1.2.0.0-beta2]"},
		{"testParseConstraintsMultiWithStabilities", ">2.0@stable,<=3.0@dev", "[> 2.0.0.0 <= 3.0.0.0-dev]"},
		{"testParseConstraintsMultiWithStabilitiesWildcard", ">2.0@stable,@dev", "[> 2.0.0.0 *]"},
		{"testParseConstraintsMultiWithStabilitiesZero", ">2.0@stable || 0@dev", "[> 2.0.0.0 || == 0.0.0.0]"},
	}
	for _, tt := range tests {
		t.Run(tt.test+"/"+tt.input, func(t *testing.T) {
			assertParsed(t, tt.input, tt.want)
		})
	}
}

// VersionParserTest::testParseConstraintsNudgesRubyDevsTowardsThePathOfRighteousness
func TestNewConstraints_TildeGreaterThan(t *testing.T) {
	_, err := NewConstraints("~>1.2")
	assert.ErrorContains(t, err, `invalid operator "~>", you probably meant to use the "~" operator`)
}

// VersionParserTest::failingConstraints, plus
// VersionParserTest::testParseConstraintsFailsOnBadReference
func TestNewConstraints_Fails(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{"empty ", ""},
		{"invalid version", "1.0.0-meh"},
		{"operator abuse", ">2.0,,<=3.0"},
		{"operator abuse/2", ">2.0 ,, <=3.0"},
		{"operator abuse/3", ">2.0 ||| <=3.0"},
		{"leading operator", ",^1@dev || ^4@dev"},
		{"leading operator/2", ",^1@dev"},
		{"leading operator/3", "|| ^1@dev"},
		{"trailing operator", "^1@dev ||"},
		{"trailing operator/2", "^1@dev ,"},
		{"caret+wildcard w/o -dev", "^2.0.*"},
		{"caret+wildcard w/o -dev/2", "^2.0.x"},
		{"caret+wildcard w/o -dev/3", "^2.0.x-beta"},
		{"caret+wildcard w/o -dev/4", "^2.*"},
		{"caret+wildcard w/o -dev/5", "^2.x"},
		{"caret+wildcard w/o -dev/6", "^2.x-beta"},
		{"caret+wildcard w/o -dev/7", "^2.1.2.*"},
		{"caret+wildcard w/o -dev/8", "^2.1.2.x"},
		{"caret+wildcard w/o -dev/9", "^2.1.2.x-beta"},
		{"tilde+wildcard w/o -dev", "~2.0.*"},
		{"tilde+wildcard w/o -dev/2", "~2.0.x"},
		{"tilde+wildcard w/o -dev/3", "~2.0.x-beta"},
		{"tilde+wildcard w/o -dev/4", "~2.*"},
		{"tilde+wildcard w/o -dev/5", "~2.x"},
		{"tilde+wildcard w/o -dev/6", "~2.x-beta"},
		{"tilde+wildcard w/o -dev/7", "~2.1.2.*"},
		{"tilde+wildcard w/o -dev/8", "~2.1.2.x"},
		{"tilde+wildcard w/o -dev/9", "~2.1.2.x-beta"},
		{"dash range with wildcard", "1.x - 2.*"},
		{"dash range with wildcards", "2.x.x.x-dev - 3.x.x.x-dev"},
		{"broken constraint with dev suffix", "^1.*-beta-dev"},
		{"broken constraint with dev suffix/2", "^1. *-dev"},
		{"broken constraint with dev suffix/3", "~1.*-beta-dev"},
		{"dev suffix conversion only works on simple strings", "1.0.0-dev<1.0.5-dev"},
		{"dev suffix conversion only works on simple strings/2", "*-dev"},
		{"just an operator", "^"},
		{"just an operator/2", "^8 || ^"},
		{"just an operator/3", "~"},
		{"just an operator/4", "~1 ~"},

		// testParseConstraintsFailsOnBadReference
		{"bad reference", "1.0#abcd123"},
		{"bad reference/2", "1.0#trunk/@123"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewConstraints(tt.input)
			assert.Error(t, err)
		})
	}
}

// VersionParserTest::testManipulateVersionStringWithReturnNull
func TestManipulateVersionString_CarryOverflow(t *testing.T) {
	_, ok := manipulateVersionString([]string{"-1", "-3", "-2", "-5", "-9"}, 1, 2, "0")
	assert.False(t, ok)
}

// MultiConstraintTest::multiConstraintOptimizations
func TestNewConstraints_Optimizations(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"Test collapses contiguous", "^2.5 || ^3.0", "[>= 2.5.0.0-dev < 4.0.0.0-dev]"},
		{"Test collapses multiple contiguous", "^2.5 || ^3.0 || ^4.0", "[>= 2.5.0.0-dev < 5.0.0.0-dev]"},
		{
			"Test does not collapse when one side is more complex", "~2.5.9 || ~2.6, >=2.6.2",
			"[[>= 2.5.9.0-dev < 2.6.0.0-dev] || [>= 2.6.0.0-dev < 3.0.0.0-dev >= 2.6.2.0-dev]]",
		},
		{
			"Test does not collapse multiple contiguous with other constraint but collapses the end", "^1.0 || ^2.0 !=2.0.1 || ^3.0 || ^4.0",
			"[[>= 1.0.0.0-dev < 2.0.0.0-dev] || [>= 2.0.0.0-dev < 3.0.0.0-dev != 2.0.1.0] || [>= 3.0.0.0-dev < 5.0.0.0-dev]]",
		},
		{
			"Test does not collapse multiple contiguous with multiple other constraint", "^1.0 != 1.0.1 || ^2.0 !=2.0.1 || ^3.0 || ^4.0 != 4.0.1",
			"[[>= 1.0.0.0-dev < 2.0.0.0-dev != 1.0.1.0] || [>= 2.0.0.0-dev < 3.0.0.0-dev != 2.0.1.0] || [>= 3.0.0.0-dev < 4.0.0.0-dev] || [>= 4.0.0.0-dev < 5.0.0.0-dev != 4.0.1.0]]",
		},
		{
			"Test does not collapse if contiguous range and other constraints also apply", "~0.1 || ~1.0 !=1.0.1",
			"[[>= 0.1.0.0-dev < 1.0.0.0-dev] || [>= 1.0.0.0-dev < 2.0.0.0-dev != 1.0.1.0]]",
		},
		{
			"Parse caret constraints must not collapse if non contiguous range", "^0.2 || ^1.0",
			"[[>= 0.2.0.0-dev < 0.3.0.0-dev] || [>= 1.0.0.0-dev < 2.0.0.0-dev]]",
		},
		{
			"Must not collapse if not contiguous range but collapse following constraints", "^0.1 || ^1.0 || ^2.0",
			"[[>= 0.1.0.0-dev < 0.2.0.0-dev] || [>= 1.0.0.0-dev < 3.0.0.0-dev]]",
		},
		{
			"Must not collapse other constraint not in range", "^1.0 || 2.1 || ^3.0",
			"[[>= 1.0.0.0-dev < 2.0.0.0-dev] || == 2.1.0.0 || [>= 3.0.0.0-dev < 4.0.0.0-dev]]",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertParsed(t, tt.input, tt.want)
		})
	}
}

// VersionParserTest::testComplexConjunctive
func TestConstraints_CheckComplexConjunctive(t *testing.T) {
	c, err := NewConstraints("~0.1 || ~1.0 !=1.0.1")
	require.NoError(t, err)
	v, err := NewVersion("1.0.1")
	require.NoError(t, err)
	assert.False(t, c.Check(v), `"~0.1 || ~1.0 !=1.0.1" should not allow version "1.0.1.0"`)
}

// ConstraintTest::successfulVersionMatches and failingVersionMatches.
// Composer matches two constraints against each other there. Only the rows
// where one side is "==" check a version against a constraint, which is what
// this library does, so only those are ported: "== 2" and "< 3" becomes the
// version 2 checked against "< 3". The rows with no "==" side intersect two
// ranges and are left out. The versions are used as they are, like in Composer.
func TestConstraint_Check(t *testing.T) {
	tests := []struct {
		requireOperator string
		requireVersion  string
		provideOperator string
		provideVersion  string
		want            bool
	}{
		// successfulVersionMatches
		{"==", "2", "==", "2", true},
		{"==", "2", "<", "3", true},
		{"==", "2", "<=", "2", true},
		{"==", "2", "<=", "3", true},
		{"==", "2", ">=", "1", true},
		{"==", "2", ">=", "2", true},
		{"==", "2", ">", "1", true},
		{"==", "2", "!=", "1", true},
		{"==", "2", "!=", "3", true},
		{"<", "2", "==", "1", true},
		{"<=", "2", "==", "1", true},
		{"<=", "2", "==", "2", true},
		{">=", "2", "==", "2", true},
		{">=", "2", "==", "3", true},
		{">", "2", "==", "3", true},
		{"!=", "2", "==", "1", true},
		{"!=", "2", "==", "3", true},
		// branch names
		{"==", "dev-foo-bar", "==", "dev-foo-bar", true},
		{"==", "dev-events+issue-17", "==", "dev-events+issue-17", true},
		{"==", "dev-foo-bar", "!=", "dev-foo-xyz", true},
		// numbers vs branches
		{"==", "0.12", "!=", "dev-foo", true},
		{"!=", "0.12", "==", "dev-foo", true},

		// failingVersionMatches
		{"==", "2", "==", "1", false},
		{"==", "2", "==", "3", false},
		{"==", "2", "<", "1", false},
		{"==", "2", "<", "2", false},
		{"==", "2", "<=", "1", false},
		{"==", "2", ">=", "3", false},
		{"==", "2", ">", "2", false},
		{"==", "2", ">", "3", false},
		{"==", "2", "!=", "2", false},
		{"<", "2", "==", "2", false},
		{"<", "2", "==", "3", false},
		{"<=", "2", "==", "3", false},
		{">=", "2", "==", "1", false},
		{">", "2", "==", "1", false},
		{">", "2", "==", "2", false},
		{"!=", "2", "==", "2", false},
		{"==", "2.0-b2", "<", "2.0-beta2", false},
		{"==", "dev-foo-dist", "==", "dev-foo-zist", false},
		// different branch names
		{"==", "dev-foo-bar", "==", "dev-foo-xyz", false},
		{"==", "dev-foo-bar", "<", "dev-foo-xyz", false},
		{"==", "dev-foo-bar", "<=", "dev-foo-xyz", false},
		{"==", "dev-foo-bar", ">=", "dev-foo-xyz", false},
		{"==", "dev-foo-bar", ">", "dev-foo-xyz", false},
		{"<", "dev-foo-bar", "==", "dev-foo-xyz", false},
		{"<=", "dev-foo-bar", "==", "dev-foo-xyz", false},
		{">=", "dev-foo-bar", "==", "dev-foo-xyz", false},
		{">", "dev-foo-bar", "==", "dev-foo-xyz", false},
		// same branch names
		{"==", "dev-foo-bar", "<", "dev-foo-bar", false},
		{"==", "dev-foo-bar", "<=", "dev-foo-bar", false},
		{"==", "dev-foo-bar", ">=", "dev-foo-bar", false},
		{"==", "dev-foo-bar", ">", "dev-foo-bar", false},
		{"==", "dev-foo-bar", "!=", "dev-foo-bar", false},
		{"<", "dev-foo-bar", "==", "dev-foo-bar", false},
		{"<=", "dev-foo-bar", "==", "dev-foo-bar", false},
		{">=", "dev-foo-bar", "==", "dev-foo-bar", false},
		{">", "dev-foo-bar", "==", "dev-foo-bar", false},
		// branch vs number, not comparable so mostly false
		{"==", "0.12", "==", "dev-foo", false},
		{"==", "0.12", "<", "dev-foo", false},
		{"==", "0.12", "<=", "dev-foo", false},
		{"==", "0.12", ">=", "dev-foo", false},
		{"==", "0.12", ">", "dev-foo", false},
		{"<", "0.12", "==", "dev-foo", false},
		{"<=", "0.12", "==", "dev-foo", false},
		{">=", "0.12", "==", "dev-foo", false},
		{">", "0.12", "==", "dev-foo", false},
	}
	for _, tt := range tests {
		name := fmt.Sprintf("%s %s and %s %s", tt.requireOperator, tt.requireVersion, tt.provideOperator, tt.provideVersion)
		t.Run(name, func(t *testing.T) {
			// the operation should be commutative, so the "==" side is the version
			version := tt.requireVersion
			c := constraint{operator: tt.provideOperator, version: tt.provideVersion}
			if tt.provideOperator == "==" && tt.requireOperator != "==" {
				version = tt.provideVersion
				c = constraint{operator: tt.requireOperator, version: tt.requireVersion}
			}
			assert.Equal(t, tt.want, c.check(version))

			if tt.requireOperator == "==" && tt.provideOperator == "==" {
				c = constraint{operator: tt.requireOperator, version: tt.requireVersion}
				assert.Equal(t, tt.want, c.check(tt.provideVersion))
			}
		})
	}
}

// MultiConstraintTest::testMultiVersionMatchSucceeds, testMultiVersionMatchFails,
// testMultiConstraintNotconjunctiveFillWithFalse, and the matches tests of
// MatchAllConstraintTest. The constraints are built directly like in Composer.
func TestConstraints_CheckMulti(t *testing.T) {
	tests := []struct {
		test        string
		constraints [][]constraint
		version     string
		want        bool
	}{
		{
			"testMultiVersionMatchSucceeds",
			[][]constraint{{{">", "1.0"}, {"<", "1.2"}}},
			"1.1", true,
		},
		{
			"testMultiVersionMatchFails",
			[][]constraint{{{">", "1.0"}, {"<", "1.2"}}},
			"1.2", false,
		},
		{
			"testMultiConstraintNotconjunctiveFillWithFalse",
			[][]constraint{{{">", "dev-foo"}}, {{">", "dev-bar"}}},
			"1.1", false,
		},
		{
			"MatchAllConstraintTest::testMatches",
			[][]constraint{{{}}},
			"1.1", true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.test, func(t *testing.T) {
			cs := Constraints{constraints: tt.constraints}
			assert.Equal(t, tt.want, cs.Check(Version{normalized: tt.version}))
		})
	}
}

// MultiConstraintTest::testMatchAllConstraintWithinConjunctiveMultiConstraint
// and testMatchAllConstraintWithinDisjunctiveMultiConstraint
func TestConstraints_MatchAllString(t *testing.T) {
	cs := Constraints{constraints: [][]constraint{{{">=", "2.5.0.0-dev"}, {"<=", "3.0.0.0-dev"}, {}}}}
	assert.Equal(t, "[>= 2.5.0.0-dev <= 3.0.0.0-dev *]", cs.composerString())

	cs = Constraints{constraints: [][]constraint{{{">=", "2.5.0.0-dev"}}, {{}}}}
	assert.Equal(t, "[>= 2.5.0.0-dev || *]", cs.composerString())
}

// CompilingMatcherTest::testMatch, testCacheKey and
// testCacheSeparatesOperatorsConstraintsAndVersions, for the rows that match a
// version (Constraint::OP_EQ). The constraints are built directly like in Composer.
func TestConstraint_CheckCompilingMatcher(t *testing.T) {
	tests := []struct {
		test     string
		operator string
		version  string
		against  string
		want     bool
	}{
		{"testMatch", ">=", "1", "2", true},
		{"testCacheKey", ">=", "2.11", "1.0", false},
		{"testCacheKey", ">=", "2.1", "11.0", true},
		{"testCacheSeparatesOperatorsConstraintsAndVersions", ">=", "2", "1", false},
		{"testCacheSeparatesOperatorsConstraintsAndVersions", "<", "2", "1", true},
		{"testCacheSeparatesOperatorsConstraintsAndVersions", ">=", "2", "3", true},
	}
	for _, tt := range tests {
		t.Run(tt.test+"/"+tt.operator+tt.version+" "+tt.against, func(t *testing.T) {
			c := constraint{operator: tt.operator, version: tt.version}
			assert.Equal(t, tt.want, c.check(tt.against))
		})
	}
}

// SemverTest::satisfiesProviderPositive and satisfiesProviderNegative,
// then the cases generated with composer/semver from hack/input.csv,
// which include the scenarios of https://github.com/aquasecurity/trivy/issues/11630
func TestConstraints_Check(t *testing.T) {
	tests := []struct {
		version    string
		constraint string
		want       bool
	}{
		// satisfiesProviderPositive
		{"1.2.3", "1.0.0 - 2.0.0", true},
		{"1.2.3", "^1.2.3+build", true},
		{"1.3.0", "^1.2.3+build", true},
		{"2.4.3-alpha", "1.2.3+asdf - 2.4.3+asdf", true},
		{"1.3.0-beta", ">1.2", true},
		{"1.2.3-beta", "<=1.2.3", true},
		{"1.2.3-beta", "^1.2.3", true},
		{"1.2.3", "1.2.3+asdf - 2.4.3+asdf", true},
		{"1.0.0", "1.0.0", true},
		{"1.2.3", "*", true},
		{"v1.2.3", "*", true},
		{"1.0.0", ">=1.0.0", true},
		{"1.0.1", ">=1.0.0", true},
		{"1.1.0", ">=1.0.0", true},
		{"1.0.1", ">1.0.0", true},
		{"1.1.0", ">1.0.0", true},
		{"2.0.0", "<=2.0.0", true},
		{"1.9999.9999", "<=2.0.0", true},
		{"0.2.9", "<=2.0.0", true},
		{"1.9999.9999", "<2.0.0", true},
		{"0.2.9", "<2.0.0", true},
		{"1.0.0", ">= 1.0.0", true},
		{"1.0.1", ">=  1.0.0", true},
		{"1.1.0", ">=   1.0.0", true},
		{"1.0.1", "> 1.0.0", true},
		{"1.1.0", ">  1.0.0", true},
		{"2.0.0", "<=   2.0.0", true},
		{"1.9999.9999", "<= 2.0.0", true},
		{"0.2.9", "<=  2.0.0", true},
		{"1.9999.9999", "<    2.0.0", true},
		{"0.2.9", "<\t2.0.0", true},
		{"v0.1.97", ">=0.1.97", true},
		{"0.1.97", ">=0.1.97", true},
		{"1.2.4", "0.1.20 || 1.2.4", true},
		{"0.0.0", ">=0.2.3 || <0.0.1", true},
		{"0.2.3", ">=0.2.3 || <0.0.1", true},
		{"0.2.4", ">=0.2.3 || <0.0.1", true},
		{"2.1.3", "2.x.x", true},
		{"1.2.3", "1.2.x", true},
		{"2.1.3", "1.2.x || 2.x", true},
		{"1.2.3", "1.2.x || 2.x", true},
		{"1.2.3", "x", true},
		{"2.1.3", "2.*.*", true},
		{"1.2.3", "1.2.*", true},
		{"2.1.3", "1.2.* || 2.*", true},
		{"1.2.3", "1.2.* || 2.*", true},
		{"1.2.3", "*", true},
		{"2.9.0", "~2.4", true}, // >=2.4.0 <3.0.0
		{"2.4.5", "~2.4", true},
		{"1.2.3", "~1", true},   // >=1.0.0 <2.0.0
		{"1.4.7", "~1.0", true}, // >=1.0.0 <2.0.0
		{"1.0.0", ">=1", true},
		{"1.0.0", ">= 1", true},
		{"1.2.8", ">1.2", true}, // >1.2.0
		{"1.1.1", "<1.2", true}, // <1.2.0
		{"1.1.1", "< 1.2", true},
		{"1.2.3", "~1.2.1 >=1.2.3", true},
		{"1.2.3", "~1.2.1 =1.2.3", true},
		{"1.2.3", "~1.2.1 1.2.3", true},
		{"1.2.3", "~1.2.1 >=1.2.3 1.2.3", true},
		{"1.2.3", "~1.2.1 1.2.3 >=1.2.3", true},
		{"1.2.3", "~1.2.1 1.2.3", true},
		{"1.2.3", ">=1.2.1 1.2.3", true},
		{"1.2.3", "1.2.3 >=1.2.1", true},
		{"1.2.3", ">=1.2.3 >=1.2.1", true},
		{"1.2.3", ">=1.2.1 >=1.2.3", true},
		{"1.2.8", ">=1.2", true},
		{"1.8.1", "^1.2.3", true},
		{"0.1.2", "^0.1.2", true},
		{"0.1.2", "^0.1", true},
		{"1.4.2", "^1.2", true},
		{"1.4.2", "^1.2 ^1", true},
		{"0.0.1-beta", "^0.0.1-alpha", true},

		// satisfiesProviderNegative
		{"2.2.3", "1.0.0 - 2.0.0", false},
		{"2.0.0", "^1.2.3+build", false},
		{"1.2.0", "^1.2.3+build", false},
		{"1.0.0beta", "1", false},
		{"1.0.0beta", "<1", false},
		{"1.0.0beta", "< 1", false},
		{"1.0.1", "1.0.0", false},
		{"0.0.0", ">=1.0.0", false},
		{"0.0.1", ">=1.0.0", false},
		{"0.1.0", ">=1.0.0", false},
		{"0.0.1", ">1.0.0", false},
		{"0.1.0", ">1.0.0", false},
		{"3.0.0", "<=2.0.0", false},
		{"2.9999.9999", "<=2.0.0", false},
		{"2.2.9", "<=2.0.0", false},
		{"2.9999.9999", "<2.0.0", false},
		{"2.2.9", "<2.0.0", false},
		{"v0.1.93", ">=0.1.97", false},
		{"0.1.93", ">=0.1.97", false},
		{"1.2.3", "0.1.20 || 1.2.4", false},
		{"0.0.3", ">=0.2.3 || <0.0.1", false},
		{"0.2.2", ">=0.2.3 || <0.0.1", false},
		{"1.1.3", "2.x.x", false},
		{"3.1.3", "2.x.x", false},
		{"1.3.3", "1.2.x", false},
		{"3.1.3", "1.2.x || 2.x", false},
		{"1.1.3", "1.2.x || 2.x", false},
		{"1.1.3", "2.*.*", false},
		{"3.1.3", "2.*.*", false},
		{"1.3.3", "1.2.*", false},
		{"3.1.3", "1.2.* || 2.*", false},
		{"1.1.3", "1.2.* || 2.*", false},
		{"1.1.2", "2", false},
		{"2.4.1", "2.3", false},
		{"3.0.0", "~2.4", false}, // >=2.4.0 <3.0.0
		{"2.3.9", "~2.4", false},
		{"0.2.3", "~1", false}, // >=1.0.0 <2.0.0
		{"1.0.0", "<1", false},
		{"1.1.1", ">=1.2", false},
		{"2.0.0beta", "1", false},
		{"0.5.4-alpha", "~v0.5.4-beta", false},
		{"1.2.3-beta", "<1.2.3", false},
		{"2.0.0-alpha", "^1.2.3", false},
		{"1.2.2", "^1.2.3", false},
		{"1.1.9", "^1.2", false},
	}
	for _, tt := range append(tests, autoGeneratedTests...) {
		t.Run(fmt.Sprintf("%s vs %s", tt.constraint, tt.version), func(t *testing.T) {
			c, err := NewConstraints(tt.constraint)
			require.NoError(t, err)

			v, err := NewVersion(tt.version)
			require.NoError(t, err)

			assert.Equal(t, tt.want, c.Check(v))
		})
	}
}

// SemverTest::satisfiedByProvider
func TestConstraints_SatisfiedBy(t *testing.T) {
	tests := []struct {
		constraint string
		versions   []string
		want       []string
	}{
		{
			"~1.0",
			[]string{"1.0", "1.2", "1.9999.9999", "2.0", "2.1", "0.9999.9999"},
			[]string{"1.0", "1.2", "1.9999.9999"},
		},
		{
			">1.0 <3.0 || >=4.0",
			[]string{"1.0", "1.1", "2.9999.9999", "3.0", "3.1", "3.9999.9999", "4.0", "4.1"},
			[]string{"1.1", "2.9999.9999", "4.0", "4.1"},
		},
		{
			"^0.2.0",
			[]string{"0.1.1", "0.1.9999", "0.2.0", "0.2.1", "0.3.0"},
			[]string{"0.2.0", "0.2.1"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.constraint, func(t *testing.T) {
			c, err := NewConstraints(tt.constraint)
			require.NoError(t, err)

			var got []string
			for _, raw := range tt.versions {
				v, err := NewVersion(raw)
				require.NoError(t, err)
				if c.Check(v) {
					got = append(got, raw)
				}
			}
			assert.Equal(t, tt.want, got)
		})
	}
}
