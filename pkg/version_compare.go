package composer

import (
	"strings"
)

// This file is a port of PHP's version_compare(), which Composer uses to order
// normalized versions:
// https://github.com/php/php-src/blob/PHP-8.5/ext/standard/versioning.c
//
// PHP 8.4 changed it in two ways that are ported here: a trailing "." is dropped
// and numbers of any length are compared by value.

// specialForms lists the version forms PHP knows about, in the order PHP checks
// them. A form matches when the element starts with its name, so "patch" is read
// as "p" and "alpha1" as "alpha". Anything that matches no form ranks below "dev".
var specialForms = []struct {
	name  string
	order int
}{
	{"dev", 0},
	{"alpha", 1},
	{"a", 1},
	{"beta", 2},
	{"b", 2},
	{"RC", 3},
	{"rc", 3},
	{"#", 4},
	{"pl", 5},
	{"p", 5},
}

// numberForm is the form PHP uses for a numeric element when it is compared
// against a non-numeric one. It matches the "#" form, so it ranks above RC and
// below "pl" and "p".
const numberForm = "#N#"

func isDigit(c byte) bool {
	return c >= '0' && c <= '9'
}

func isAlnum(c byte) bool {
	return isDigit(c) || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

// canonicalizeVersion ports php_canonicalize_version. It turns "-", "_" and "+"
// into ".", inserts a "." wherever a digit meets a non-digit, and replaces any
// other non-alphanumeric character with ".", never writing two dots in a row.
// The first character is copied as is.
func canonicalizeVersion(version string) string {
	if version == "" {
		return ""
	}

	buf := make([]byte, 0, len(version)*2)
	lp := version[0]
	buf = append(buf, lp)

	for i := 1; i < len(version); i++ {
		c := version[i]
		lq := buf[len(buf)-1]
		isdig := func(x byte) bool { return isDigit(x) && x != '.' }
		isndig := func(x byte) bool { return !isDigit(x) && x != '.' }

		switch {
		case c == '-' || c == '_' || c == '+':
			if lq != '.' {
				buf = append(buf, '.')
			}
		case (isndig(lp) && isdig(c)) || (isdig(lp) && isndig(c)):
			if lq != '.' {
				buf = append(buf, '.')
			}
			buf = append(buf, c)
		case !isAlnum(c):
			if lq != '.' {
				buf = append(buf, '.')
			}
		default:
			buf = append(buf, c)
		}
		lp = c
	}

	// Check if the last component is empty (i.e. the last character is a dot)
	// and remove it if it is.
	if buf[len(buf)-1] == '.' {
		buf = buf[:len(buf)-1]
	}

	return string(buf)
}

// compareSpecialForms ports compare_special_version_forms.
func compareSpecialForms(form1, form2 string) int {
	found1, found2 := -1, -1
	for _, f := range specialForms {
		if strings.HasPrefix(form1, f.name) {
			found1 = f.order
			break
		}
	}
	for _, f := range specialForms {
		if strings.HasPrefix(form2, f.name) {
			found2 = f.order
			break
		}
	}
	return sign(found1 - found2)
}

// compareNumericForms ports compare_numeric_version_forms. It compares the
// leading digits of two elements by value, whatever their length.
func compareNumericForms(num1, num2 string) int {
	num1 = strings.TrimLeft(num1, "0")
	num2 = strings.TrimLeft(num2, "0")

	len1, len2 := leadingDigits(num1), leadingDigits(num2)
	if len1 != len2 {
		return sign(len1 - len2)
	}

	return strings.Compare(num1[:len1], num2[:len2])
}

func leadingDigits(s string) int {
	n := 0
	for n < len(s) && isDigit(s[n]) {
		n++
	}
	return n
}

func sign(x int) int {
	switch {
	case x < 0:
		return -1
	case x > 0:
		return 1
	}
	return 0
}

// phpVersionCompare ports php_version_compare and returns -1, 0 or 1.
func phpVersionCompare(origVer1, origVer2 string) int {
	if origVer1 == "" || origVer2 == "" {
		switch {
		case origVer1 == "" && origVer2 == "":
			return 0
		case origVer1 != "":
			return 1
		default:
			return -1
		}
	}

	ver1, ver2 := origVer1, origVer2
	if ver1[0] != '#' {
		ver1 = canonicalizeVersion(ver1)
	}
	if ver2[0] != '#' {
		ver2 = canonicalizeVersion(ver2)
	}

	// p1 and p2 are the offsets of the current elements. hasNext1 and hasNext2
	// mirror the n1 and n2 pointers of the C code: they are true while a "."
	// follows the current element.
	p1, p2 := 0, 0
	hasNext1, hasNext2 := true, true
	compare := 0

	for p1 < len(ver1) && p2 < len(ver2) && hasNext1 && hasNext2 {
		elem1, next1 := element(ver1, p1)
		elem2, next2 := element(ver2, p2)
		hasNext1, hasNext2 = next1 >= 0, next2 >= 0

		digit1 := elem1 != "" && isDigit(elem1[0])
		digit2 := elem2 != "" && isDigit(elem2[0])
		switch {
		case digit1 && digit2:
			compare = compareNumericForms(elem1, elem2)
		case !digit1 && !digit2:
			compare = compareSpecialForms(elem1, elem2)
		case digit1:
			compare = compareSpecialForms(numberForm, elem2)
		default:
			compare = compareSpecialForms(elem1, numberForm)
		}
		if compare != 0 {
			break
		}

		if hasNext1 {
			p1 = next1
		}
		if hasNext2 {
			p2 = next2
		}
	}

	if compare == 0 {
		switch {
		case hasNext1:
			if p1 < len(ver1) && isDigit(ver1[p1]) {
				compare = 1
			} else {
				compare = phpVersionCompare(ver1[p1:], numberForm)
			}
		case hasNext2:
			if p2 < len(ver2) && isDigit(ver2[p2]) {
				compare = -1
			} else {
				compare = phpVersionCompare(numberForm, ver2[p2:])
			}
		}
	}

	return compare
}

// element returns the element of v that starts at offset p, and the offset of
// the next element, or -1 when it is the last one.
func element(v string, p int) (string, int) {
	if i := strings.IndexByte(v[p:], '.'); i >= 0 {
		return v[p : p+i], p + i + 1
	}
	return v[p:], -1
}

// phpVersionCompareOp ports version_compare() called with an operator.
func phpVersionCompareOp(v1, v2, operator string) bool {
	c := phpVersionCompare(v1, v2)
	switch operator {
	case "<", "lt":
		return c == -1
	case "<=", "le":
		return c != 1
	case ">", "gt":
		return c == 1
	case ">=", "ge":
		return c != -1
	case "==", "=", "eq":
		return c == 0
	case "!=", "<>", "ne":
		return c != 0
	}
	return false
}
