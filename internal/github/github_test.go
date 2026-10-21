package github

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestParseReadsWhatPeoplePaste(t *testing.T) {
	want := Repo{Owner: "immich-app", Name: "immich"}
	for _, link := range []string{
		"https://github.com/immich-app/immich",
		"https://github.com/immich-app/immich/",
		"https://github.com/immich-app/immich.git",
		"http://www.github.com/immich-app/immich",
		"github.com/immich-app/immich",
		"  https://github.com/immich-app/immich/tree/main/server  ",
	} {
		got, err := Parse(link)
		if err != nil || got != want {
			t.Errorf("Parse(%q) = %+v, %v; want %+v", link, got, err, want)
		}
	}
}

func TestParseRefusesWhatIsNotAGitHubRepository(t *testing.T) {
	for _, link := range []string{
		"",
		"https://gitlab.com/immich-app/immich",
		"https://github.com/immich-app",
		"https://github.com/",
		"ftp://github.com/immich-app/immich",
		"https://github.com/-bad/immich",
		"https://github.com/immich-app/..",
		"https://github.com/immich-app/im mich",
		"https://github.com.evil.example/immich-app/immich",
	} {
		if got, err := Parse(link); err == nil {
			t.Errorf("Parse(%q) = %+v, want an error", link, got)
		}
	}
}

func TestParseHeadReadsTheDefaultBranchAndItsCommit(t *testing.T) {
	out := "ref: refs/heads/main\tHEAD\n2f1f8b1e6b1c2c6ff9d26bc1a4c8d1f3b0c9e7aa\tHEAD\n"
	branch, commit, err := parseHead([]byte(out))
	if err != nil || branch != "main" || commit != "2f1f8b1e6b1c2c6ff9d26bc1a4c8d1f3b0c9e7aa" {
		t.Errorf("parseHead = %q, %q, %v", branch, commit, err)
	}
	if _, _, err := parseHead([]byte("ref: refs/heads/main\tHEAD\n")); err == nil {
		t.Error("an empty repository parsed as having a commit")
	}
}

// The clone stops once it outgrows its limit, whatever GitHub reported. It reaches GitHub, so it
// runs only when asked: ARCHDOC_NETWORK_TESTS=1.
func TestCloneStopsAtTheLimit(t *testing.T) {
	if os.Getenv("ARCHDOC_NETWORK_TESTS") == "" {
		t.Skip("reaches GitHub; set ARCHDOC_NETWORK_TESTS=1")
	}
	ctx := context.Background()
	r := Repo{Owner: "immich-app", Name: "immich"}
	_, commit, err := Head(ctx, r)
	if err != nil {
		t.Fatal(err)
	}
	err = Clone(ctx, r, commit, filepath.Join(t.TempDir(), "repo"), 256<<10)
	var tooLarge ErrTooLarge
	if !errors.As(err, &tooLarge) {
		t.Fatalf("Clone with a 256 KB limit = %v, want ErrTooLarge", err)
	}
	t.Log(err)
}
