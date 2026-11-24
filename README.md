# go-composer-version

![Test](https://github.com/aquasecurity/go-composer-version/workflows/Test/badge.svg?branch=main)
[![Go Report Card](https://goreportcard.com/badge/github.com/aquasecurity/go-composer-version)](https://goreportcard.com/report/github.com/aquasecurity/go-composer-version)
![GitHub](https://img.shields.io/github/license/aquasecurity/go-composer-version)

go-composer-version is a library for parsing Composer (PHP) versions and version constraints, and verifying versions against a set of constraints.
go-composer-version can sort a collection of versions properly, handles stability suffixes such as `-beta1`, `-RC1` and patch releases such as `-p1`, etc.

It follows the rules of [composer/semver](https://github.com/composer/semver) 3.6.0:

- versions are normalized like `VersionParser::normalize` (`v2.4.6-p1` becomes `2.4.6.0-patch1`), and the versions Composer rejects (e.g. `1.0.0.0.0`, `1.0.0-x`) are rejected;
- versions are ordered like PHP's `version_compare`: `dev` < `alpha` < `beta` < `RC` < release < `patch`;
- constraints are parsed and matched like `VersionParser::parseConstraints` and `Semver::satisfies`.

For more details, see [here](https://getcomposer.org/doc/articles/versions.md).

## Usage
### Version Parsing and Comparison

See [example](./examples/comparison/main.go)

```
v1, _ := composer.NewVersion("2.4.6")
v2, _ := composer.NewVersion("2.4.6-p1")

// Comparison example. There is also GreaterThan, Equal, and just
// a simple Compare that returns an int allowing easy >=, <=, etc.
if v1.LessThan(v2) {
	fmt.Printf("%s is less than %s", v1, v2)
}
```

### Version Constraints
See [example](./examples/constraint/main.go)

```
v, _ := composer.NewVersion("2.1.0")
c, _ := composer.NewConstraints(">= 1.0, < 1.4 || > 2.0")

if c.Check(v) {
	fmt.Printf("%s satisfies constraints '%s'", v, c)
}
```

As in Composer, a bound without a stability suffix in `>=` and `<` is read as its `-dev` version, so pre-releases of `2.0.0` match `>=2.0.0` and don't match `<2.0.0`.

### Version Sorting
See [example](./examples/sort/main.go)

```
versionsRaw := []string{"1.1.0", "0.7.1", "1.4.0-p1", "1.4.0-beta", "1.4.0", "1.4.0-alpha.1"}
versions := make([]composer.Version, len(versionsRaw))
for i, raw := range versionsRaw {
	v, _ := composer.NewVersion(raw)
	versions[i] = v
}

// After this, the versions are properly sorted
sort.Sort(composer.Collection(versions))
```

### CLI

#### Build
```
$ go build -o version cmd/version/main.go
```

#### Compare

```
$ ./version compare 2.4.6-p1 2.4.6
1
```

#### Constraint

```
$ ./version satisfy 2.4.7-beta1 ">=2.4.7"
true
```

## Status

- [x] `=`, `==`
- [x] `!=`, `<>`
- [x] `>`
- [x] `>=`
- [x] `<`
- [x] `<=`
- [x] `^` (e.g. ^1.2.3)
- [x] `~` (e.g. ~1.2)
- [x] `*`, `x` (e.g. 1.2.*)
- [x] `-` (e.g. 1.0 - 2.0)
- [x] `,` and ` ` (e.g. >=1.0, <2.0)
- [x] `||`, `|` (e.g. <1.0 || >=2.0)
- [x] stability flags (e.g. >=1.0@dev)

## Tests

The test cases are taken from the composer/semver test suite (`VersionParserTest`, `ComparatorTest`, `SemverTest`, `ConstraintTest`, `MultiConstraintTest` and `CompilingMatcherTest`), and each table names the test it comes from.
More constraint test cases are generated with composer/semver from [hack/input.csv](./hack/input.csv):

```
$ cd hack/generator && composer install && cd ../..
$ ./hack/generate.sh
```
