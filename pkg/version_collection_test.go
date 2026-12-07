package composer

import (
	"sort"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// SemverTest::sortProvider from composer/semver 3.6.0, used by testSort for
// Semver::sort and Semver::rsort, plus a Magento-like set from
// https://github.com/aquasecurity/trivy/issues/11630
func TestCollection(t *testing.T) {
	tests := []struct {
		name     string
		versions []string
		sorted   []string
		rsorted  []string
	}{
		{
			name:     "sortProvider/1",
			versions: []string{"1.0", "0.1", "0.1", "3.2.1", "2.4.0-alpha", "2.4.0"},
			sorted:   []string{"0.1", "0.1", "1.0", "2.4.0-alpha", "2.4.0", "3.2.1"},
			rsorted:  []string{"3.2.1", "2.4.0", "2.4.0-alpha", "1.0", "0.1", "0.1"},
		},
		{
			name:     "sortProvider/2",
			versions: []string{"dev-foo", "dev-master", "1.0", "50.2"},
			sorted:   []string{"dev-foo", "1.0", "50.2", "dev-master"},
			rsorted:  []string{"dev-master", "50.2", "1.0", "dev-foo"},
		},
		{
			name:     "trivy#11630 patch releases",
			versions: []string{"2.4.7-p1", "2.4.6", "2.4.7-beta1", "2.4.6-p10", "2.4.7", "2.4.6-p8", "2.4.7-RC1", "2.4.7-dev"},
			sorted:   []string{"2.4.6", "2.4.6-p8", "2.4.6-p10", "2.4.7-dev", "2.4.7-beta1", "2.4.7-RC1", "2.4.7", "2.4.7-p1"},
			rsorted:  []string{"2.4.7-p1", "2.4.7", "2.4.7-RC1", "2.4.7-beta1", "2.4.7-dev", "2.4.6-p10", "2.4.6-p8", "2.4.6"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			versions := make([]Version, len(tt.versions))
			for i, raw := range tt.versions {
				v, err := NewVersion(raw)
				require.NoError(t, err)
				versions[i] = v
			}

			sort.Sort(Collection(versions))
			assert.Equal(t, tt.sorted, toStrings(versions))

			sort.Sort(sort.Reverse(Collection(versions)))
			assert.Equal(t, tt.rsorted, toStrings(versions))
		})
	}
}

func toStrings(versions []Version) []string {
	got := make([]string, len(versions))
	for i, v := range versions {
		got[i] = v.String()
	}
	return got
}
