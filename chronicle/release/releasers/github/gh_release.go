package github

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/shurcooL/githubv4"
	"golang.org/x/oauth2"
)

type releaseFetcher func(user, repo, tag string) (*ghRelease, error)

type ghRelease struct {
	Tag          string
	Date         time.Time
	IsLatest     bool
	IsDraft      bool
	IsPrerelease bool
}

// latestPublishedRelease returns the newest release that is neither a draft nor a
// prerelease. RC and other pre-release entries are ignored so that version
// speculation and changelog ranges always start from a stable release.
func latestPublishedRelease(releases []ghRelease) *ghRelease {
	for i := range releases {
		if releases[i].IsDraft || releases[i].IsPrerelease {
			continue
		}
		return &releases[i]
	}
	return nil
}

// fetchLatestNonDraftRelease returns the most recently created published stable
// release for the given repo, or nil if the repo has none. It queries newest-first
// and skips drafts and pre-releases, only paginating if an entire page is skipped
// (rare in practice).
func fetchLatestNonDraftRelease(user, repo string) (*ghRelease, error) {
	src := oauth2.StaticTokenSource(
		// TODO: DI this
		&oauth2.Token{AccessToken: os.Getenv("GITHUB_TOKEN")},
	)
	httpClient := oauth2.NewClient(context.Background(), src)
	client := githubv4.NewClient(httpClient)

	// TODO: act on hitting a rate limit
	type rateLimit struct {
		Cost      githubv4.Int
		Limit     githubv4.Int
		Remaining githubv4.Int
		ResetAt   githubv4.DateTime
	}

	var query struct {
		Repository struct {
			DatabaseID githubv4.Int
			URL        githubv4.URI
			Releases   struct {
				PageInfo struct {
					EndCursor   githubv4.String
					HasNextPage bool
				}
				Edges []struct {
					Node struct {
						TagName      githubv4.String
						IsLatest     githubv4.Boolean
						IsDraft      githubv4.Boolean
						IsPrerelease githubv4.Boolean
						PublishedAt  githubv4.DateTime
					}
				}
			} `graphql:"releases(first:100, after:$releasesCursor, orderBy:{field:CREATED_AT, direction:DESC})"`
		} `graphql:"repository(owner:$repositoryOwner, name:$repositoryName)"`

		RateLimit rateLimit
	}
	variables := repoQueryVariables(user, repo)
	variables["releasesCursor"] = (*githubv4.String)(nil) // null after argument to get first page.

	for {
		err := client.Query(context.Background(), &query, variables)
		if err != nil {
			return nil, explainGithubAPIError("query GitHub releases", user, repo, err)
		}

		pageReleases := make([]ghRelease, 0, len(query.Repository.Releases.Edges))
		for _, edge := range query.Repository.Releases.Edges {
			pageReleases = append(pageReleases, ghRelease{
				Tag:          string(edge.Node.TagName),
				IsLatest:     bool(edge.Node.IsLatest),
				IsDraft:      bool(edge.Node.IsDraft),
				IsPrerelease: bool(edge.Node.IsPrerelease),
				Date:         edge.Node.PublishedAt.Time,
			})
		}
		if release := latestPublishedRelease(pageReleases); release != nil {
			return release, nil
		}

		if !query.Repository.Releases.PageInfo.HasNextPage {
			return nil, nil
		}
		variables["releasesCursor"] = githubv4.NewString(query.Repository.Releases.PageInfo.EndCursor)
	}
}

func fetchRelease(user, repo, tag string) (*ghRelease, error) {
	src := oauth2.StaticTokenSource(
		// TODO: DI this
		&oauth2.Token{AccessToken: os.Getenv("GITHUB_TOKEN")},
	)
	httpClient := oauth2.NewClient(context.Background(), src)
	client := githubv4.NewClient(httpClient)

	// TODO: act on hitting a rate limit
	type rateLimit struct {
		Cost      githubv4.Int
		Limit     githubv4.Int
		Remaining githubv4.Int
		ResetAt   githubv4.DateTime
	}

	var query struct {
		Repository struct {
			DatabaseID githubv4.Int
			URL        githubv4.URI
			Release    struct {
				TagName      githubv4.String
				IsLatest     githubv4.Boolean
				IsDraft      githubv4.Boolean
				IsPrerelease githubv4.Boolean
				PublishedAt  githubv4.DateTime
			} `graphql:"release(tagName:$tagName)"`
		} `graphql:"repository(owner:$repositoryOwner, name:$repositoryName)"`

		RateLimit rateLimit
	}
	variables := repoQueryVariables(user, repo)
	variables["tagName"] = githubv4.String(tag)

	err := client.Query(context.Background(), &query, variables)
	if err != nil {
		return nil, explainGithubAPIError(fmt.Sprintf("query GitHub release tag=%q", tag), user, repo, err)
	}

	return &ghRelease{
		Tag:          string(query.Repository.Release.TagName),
		IsLatest:     bool(query.Repository.Release.IsLatest),
		IsDraft:      bool(query.Repository.Release.IsDraft),
		IsPrerelease: bool(query.Repository.Release.IsPrerelease),
		Date:         query.Repository.Release.PublishedAt.Time,
	}, nil
}
