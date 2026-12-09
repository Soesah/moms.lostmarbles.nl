package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestDeployProcess(t *testing.T) {
	if os.Getenv("DEPLOY_TEST_PROCESS") != "1" {
		return
	}
	if os.Getenv("TEST_PREFLIGHT_ONLY") == "1" {
		if _, err := checkRepository(); err != nil {
			_, _ = os.Stderr.WriteString(err.Error())
			os.Exit(1)
		}
		os.Exit(0)
	}
	if os.Getenv("TEST_UPDATE_ONLY") == "1" {
		if err := updateVersion("1.2.4"); err != nil {
			_, _ = os.Stderr.WriteString(err.Error())
			os.Exit(1)
		}
		os.Exit(0)
	}
	if err := deploy([]string{"patch"}); err != nil {
		_, _ = os.Stderr.WriteString(err.Error())
		os.Exit(1)
	}
	os.Exit(0)
}

func TestNextSemver(t *testing.T) {
	tests := []struct {
		bump string
		want string
	}{
		{"major", "4.0.0"},
		{"minor", "3.7.0"},
		{"patch", "3.6.1"},
	}
	for _, tt := range tests {
		t.Run(tt.bump, func(t *testing.T) {
			got, err := nextSemver("3.6.0", tt.bump)
			if err != nil || got != tt.want {
				t.Fatalf("nextSemver() = %q, %v; want %q", got, err, tt.want)
			}
		})
	}
	if _, err := nextSemver("3.6.0", "unsupported"); err == nil {
		t.Fatal("expected invalid bump type to fail")
	}
}

func TestDeployPreflight(t *testing.T) {
	tests := []struct {
		name string
		fail string
		env  string
		want string
	}{
		{"wrong branch", "", "TEST_BRANCH=feature", "only deploy from 'develop'"},
		{"dirty worktree", "", "TEST_STATUS=?? untracked", "worktree must be clean"},
		{"fetch failure", "git fetch origin --tags refs/heads/develop:refs/remotes/origin/develop refs/heads/master:refs/remotes/origin/master", "", "failed to fetch origin"},
		{"develop diverged", "", "DIFFERENT_REF=refs/remotes/origin/develop", "local develop must match origin/develop"},
		{"master diverged", "", "DIFFERENT_REF=refs/remotes/origin/master", "local master must match origin/master"},
		{"master not in develop", "git merge-base --is-ancestor refs/heads/master refs/heads/develop", "", "master must be an ancestor of develop"},
		{"missing Yarn", "yarn --version", "", "failed to check Yarn version"},
		{"wrong Yarn version", "", "TEST_YARN_VERSION=1.22.22", "Yarn 4.19.0 is required"},
		{"different Yarn version", "", "TEST_YARN_VERSION=4.0.0", "Yarn 4.19.0 is required"},
		{"missing Yarn pin", "", "TEST_PACKAGE_MANAGER=missing", "package.json must pin Yarn in packageManager"},
		{"classic Yarn pin", "", "TEST_PACKAGE_MANAGER=yarn@1.22.22", "Yarn 4 is required"},
		{"existing release tag", "", "TEST_TAG=v1.2.4", "release tag v1.2.4 already exists"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			output, commands, err := runDeployTest(t, tt.fail, tt.env)
			if err == nil || !strings.Contains(output, tt.want) {
				t.Fatalf("expected %q failure, got %v: %s", tt.want, err, output)
			}
			if strings.Contains(commands, "git checkout master") {
				t.Fatalf("deployment mutation ran after failed preflight: %s", commands)
			}
		})
	}
}

func TestDeployStopsOnFailure(t *testing.T) {
	steps := []string{
		"git checkout master",
		"git rebase develop",
		"yarn version 1.2.4 --immediate",
		"git add package.json",
		"git commit -m Release 1.2.4 -- package.json",
		"git tag -a v1.2.4 -m v1.2.4",
		"git push origin refs/tags/v1.2.4 -q",
		"git push origin master -q",
		"yarn run deploy",
		"git checkout develop -q",
		"git rebase master",
		"git push origin develop -q",
	}
	for _, failed := range steps {
		t.Run(failed, func(t *testing.T) {
			output, commands, err := runDeployTest(t, failed)
			if err == nil {
				t.Fatalf("expected injected failure, got output %q", output)
			}
			lines := strings.Split(strings.TrimSpace(commands), "\n")
			if got := lines[len(lines)-1]; got != failed {
				t.Fatalf("commands continued after %q: %s", failed, commands)
			}
			if strings.Contains(output, "Application test deployed successfully") {
				t.Fatalf("reported success after failure: %s", output)
			}
		})
	}
}

func TestDeploySuccessFormatting(t *testing.T) {
	output, commands, err := runDeployTest(t, "")
	if err != nil {
		t.Fatalf("deployment failed: %v: %s", err, output)
	}
	for _, line := range []string{
		"Deploying application test",
		"Switched to branch 'master'",
		"Updated to new patch version 1.2.4",
		"Tagged 'master' as 1.2.4",
		"Deployed successfully",
		"Application test deployed successfully",
	} {
		if !strings.Contains(output, line) {
			t.Errorf("success output missing %q: %s", line, output)
		}
	}
	for _, command := range []string{
		"git fetch origin --tags refs/heads/develop:refs/remotes/origin/develop refs/heads/master:refs/remotes/origin/master",
		"yarn version 1.2.4 --immediate",
		"git commit -m Release 1.2.4 -- package.json",
		"git tag -a v1.2.4 -m v1.2.4",
		"git push origin refs/tags/v1.2.4 -q",
		"git push origin master -q",
		"yarn run deploy",
		"git push origin develop -q",
	} {
		if !strings.Contains(commands, command+"\n") {
			t.Errorf("missing command %q in %s", command, commands)
		}
	}
}

func TestPreflightFetchesAndChecksRemoteBranches(t *testing.T) {
	root := t.TempDir()
	work := filepath.Join(root, "work")
	other := filepath.Join(root, "other")
	remote := filepath.Join(root, "remote.git")
	if err := os.Mkdir(work, 0755); err != nil {
		t.Fatal(err)
	}
	runGit := func(args ...string) string {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1")
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	runGit("init", "--bare", remote)
	runGit("init", "--initial-branch=develop", work)
	runGit("-C", work, "config", "user.name", "Test")
	runGit("-C", work, "config", "user.email", "test@example.invalid")
	if err := os.WriteFile(filepath.Join(work, "tracked"), []byte("initial"), 0644); err != nil {
		t.Fatal(err)
	}
	runGit("-C", work, "add", "tracked")
	runGit("-C", work, "commit", "-m", "initial")
	runGit("-C", work, "branch", "master")
	runGit("-C", work, "remote", "add", "origin", remote)
	runGit("-C", work, "push", "origin", "develop", "master")

	check := func() (string, error) {
		t.Helper()
		cmd := exec.Command(os.Args[0], "-test.run=^TestDeployProcess$")
		cmd.Dir = work
		cmd.Env = append(os.Environ(), "DEPLOY_TEST_PROCESS=1", "TEST_PREFLIGHT_ONLY=1",
			"GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1")
		out, err := cmd.CombinedOutput()
		return string(out), err
	}
	if output, err := check(); err != nil {
		t.Fatalf("preflight failed with synchronized local branches: %v: %s", err, output)
	}

	runGit("clone", "--branch", "develop", remote, other)
	runGit("-C", other, "config", "user.name", "Test")
	runGit("-C", other, "config", "user.email", "test@example.invalid")
	if err := os.WriteFile(filepath.Join(other, "tracked"), []byte("remote update"), 0644); err != nil {
		t.Fatal(err)
	}
	runGit("-C", other, "commit", "-am", "remote update")
	runGit("-C", other, "push", "origin", "develop")

	if output, err := check(); err == nil || !strings.Contains(output, "local develop must match origin/develop") {
		t.Fatalf("expected updated remote branch to fail preflight, got %v: %s", err, output)
	}
	if got, want := runGit("-C", work, "rev-parse", "refs/remotes/origin/develop"),
		runGit("-C", other, "rev-parse", "HEAD"); got != want {
		t.Fatalf("preflight did not fetch origin/develop: got %s, want %s", got, want)
	}
}

func TestUpdateVersionCreatesReleaseCommitAndAnnotatedTag(t *testing.T) {
	dir := t.TempDir()
	runGit := func(args ...string) string {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	runGit("init")
	runGit("config", "user.name", "Test")
	runGit("config", "user.email", "test@example.invalid")
	runGit("config", "commit.gpgsign", "false")
	runGit("config", "tag.gpgsign", "false")
	for name, content := range map[string]string{
		"package.json": `{"name":"test","version":"1.2.3","packageManager":"yarn@4.19.0"}`,
		"yarn.lock":    "unchanged lockfile\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}
	runGit("add", "package.json", "yarn.lock")
	runGit("commit", "-m", "initial")

	bin := filepath.Join(dir, "bin")
	if err := os.Mkdir(bin, 0755); err != nil {
		t.Fatal(err)
	}
	yarn := "#!/bin/sh\nprintf '%s' '{\"name\":\"test\",\"version\":\"1.2.4\",\"packageManager\":\"yarn@4.19.0\"}' > package.json\n"
	if err := os.WriteFile(filepath.Join(bin, "yarn"), []byte(yarn), 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Chdir(dir)

	if err := updateVersion("1.2.4"); err != nil {
		t.Fatalf("updateVersion() failed: %v", err)
	}
	if got := runGit("log", "-1", "--format=%s"); got != "Release 1.2.4" {
		t.Errorf("release commit message = %q", got)
	}
	if got := runGit("show", "--format=", "--name-only", "HEAD"); got != "package.json" {
		t.Errorf("release commit files = %q", got)
	}
	if got := runGit("cat-file", "-t", "v1.2.4"); got != "tag" {
		t.Errorf("release tag type = %q", got)
	}
	if got, head := runGit("rev-parse", "v1.2.4^{}"), runGit("rev-parse", "HEAD"); got != head {
		t.Errorf("tag points to %s, expected %s", got, head)
	}
	if got := runGit("diff", "HEAD", "--", "yarn.lock"); got != "" {
		t.Errorf("version update changed yarn.lock: %s", got)
	}
}

func runDeployTest(t *testing.T, failCommand string, extraEnv ...string) (string, string, error) {
	t.Helper()
	dir := t.TempDir()
	bin := filepath.Join(dir, "bin")
	if err := os.Mkdir(bin, 0755); err != nil {
		t.Fatal(err)
	}
	manager := "yarn@4.19.0"
	for _, entry := range extraEnv {
		if strings.HasPrefix(entry, "TEST_PACKAGE_MANAGER=") {
			manager = strings.TrimPrefix(entry, "TEST_PACKAGE_MANAGER=")
		}
	}
	manifest := `{"name":"test","version":"1.2.3","packageManager":"` + manager + `"}`
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(manifest), 0644); err != nil {
		t.Fatal(err)
	}
	script := `#!/bin/sh
command="$(basename "$0") $*"
printf '%s\n' "$command" >> "$COMMAND_LOG"
if [ "$command" = "$FAIL_COMMAND" ]; then
  echo "injected failure" >&2
  exit 1
fi
if [ "$command" = "git rev-parse --abbrev-ref HEAD" ]; then
  echo "${TEST_BRANCH:-develop}"
elif [ "$command" = "git status --porcelain --untracked-files=normal" ]; then
  echo "$TEST_STATUS"
elif [ "$1" = "rev-parse" ] && [ "$2" = "--verify" ]; then
  if [ "$3" = "$DIFFERENT_REF" ]; then echo different; else echo same; fi
elif [ "$command" = "yarn --version" ]; then
  echo "${TEST_YARN_VERSION:-4.19.0}"
elif [ "$1" = "tag" ] && [ "$2" = "--list" ]; then
  echo "$TEST_TAG"
elif [ "$command" = "yarn version 1.2.4 --immediate" ] && [ "$TEST_SKIP_VERSION" != "1" ]; then
  printf '%s' '{"name":"test","version":"1.2.4","packageManager":"yarn@4.19.0"}' > package.json
fi
`
	for _, name := range []string{"git", "yarn"} {
		if err := os.WriteFile(filepath.Join(bin, name), []byte(script), 0755); err != nil {
			t.Fatal(err)
		}
	}
	logPath := filepath.Join(dir, "commands")
	cmd := exec.Command(os.Args[0], "-test.run=^TestDeployProcess$")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(),
		"DEPLOY_TEST_PROCESS=1",
		"PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"),
		"COMMAND_LOG="+logPath,
		"FAIL_COMMAND="+failCommand,
	)
	cmd.Env = append(cmd.Env, extraEnv...)
	output, err := cmd.CombinedOutput()
	commands, readErr := os.ReadFile(logPath)
	if readErr != nil {
		t.Fatal(readErr)
	}
	return string(output), string(commands), err
}
