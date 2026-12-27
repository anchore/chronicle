package github

import (
	"fmt"
	"strings"

	"github.com/coreos/go-semver/semver"

	"github.com/anchore/chronicle/chronicle/release"
	"github.com/anchore/chronicle/internal/git"
	"github.com/anchore/chronicle/internal/log"
)

func FindChangelogEndTag(summer release.Summarizer, gitter git.Interface) (string, error) {
	// check if the current commit is tagged, then use that
	currentTag, err := gitter.HeadTag()
	if err != nil {
		return "", fmt.Errorf("problem while attempting to find HEAD tag: %w", err)
	}
	if currentTag == "" || isPrereleaseTag(currentTag) {
		return "", nil
	}

	taggedRelease, err := summer.Release(currentTag)
	if err != nil {
		// the GitHub GraphQL API returns this message body when the release for a given tag does not exist;
		// only treat that specific case as "no release yet" and propagate everything else.
		if isReleaseNotFoundErr(err) {
			log.WithFields("tag", currentTag).Debug("no GitHub release exists for HEAD tag yet")
			return currentTag, nil
		}
		return "", fmt.Errorf("unable to fetch release for tag %q: %w", currentTag, err)
	}
	if taggedRelease != nil {
		log.WithFields("tag", currentTag).Info("HEAD tag already has an associated GitHub release; ignoring")
		return "", nil
	}

	log.WithFields("tag", currentTag).Info("found tag at HEAD without an associated GitHub release")

	// a tag was found and there is no existing release for this tag
	return currentTag, nil
}

// isPrereleaseTag reports whether the tag names a semver pre-release (for
// example v0.2.0-rc2). Pre-release tags are excluded from automatic changelog
// end-tag selection so they do not become the version of the next release.
func isPrereleaseTag(tag string) bool {
	version, err := semver.NewVersion(strings.TrimPrefix(tag, "v"))
	if err != nil {
		return false
	}
	return version.PreRelease != ""
}

func isReleaseNotFoundErr(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	// known GitHub GraphQL responses for missing release lookups
	return strings.Contains(msg, "Could not resolve to a Release") ||
		strings.Contains(msg, "Could not resolve to a node with the global id")
}
