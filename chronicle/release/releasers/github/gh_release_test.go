package github

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_latestPublishedRelease(t *testing.T) {
	now := time.Now()
	tests := []struct {
		name     string
		releases []ghRelease
		want     string
	}{
		{
			name: "skips drafts and pre-releases",
			releases: []ghRelease{
				{Tag: "v0.2.0-rc2", IsPrerelease: true, Date: now},
				{Tag: "v0.2.0-rc1", IsPrerelease: true, Date: now},
				{Tag: "v0.1.0", Date: now},
			},
			want: "v0.1.0",
		},
		{
			name: "skips draft pre-release too",
			releases: []ghRelease{
				{Tag: "v0.2.0", IsDraft: true, IsPrerelease: true, Date: now},
				{Tag: "v0.1.0", Date: now},
			},
			want: "v0.1.0",
		},
		{
			name: "only pre-releases yields no stable release",
			releases: []ghRelease{
				{Tag: "v0.2.0-rc2", IsPrerelease: true, Date: now},
			},
			want: "",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := latestPublishedRelease(tt.releases)
			if tt.want == "" {
				require.Nil(t, got)
				return
			}
			require.NotNil(t, got)
			assert.Equal(t, tt.want, got.Tag)
		})
	}
}
