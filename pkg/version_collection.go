package composer

// Collection is a type that implements the sort.Interface interface
// so that versions can be sorted.
//
// It orders versions like Composer's Semver::sort: default branches
// ("dev-master", "dev-default" and "dev-trunk") come last, and other branches
// come before every numeric version.
type Collection []Version

func (v Collection) Len() int {
	return len(v)
}

func (v Collection) Less(i, j int) bool {
	left := normalizeDefaultBranch(v[i].normalized)
	right := normalizeDefaultBranch(v[j].normalized)
	if left == right {
		return false
	}
	return versionCompare(left, right, "<", true)
}

func (v Collection) Swap(i, j int) {
	v[i], v[j] = v[j], v[i]
}
