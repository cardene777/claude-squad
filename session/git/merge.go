package git

import (
	"fmt"
	"os/exec"
	"strings"
)

// MergeToBase merges the current branch into its base branch locally
func (g *GitWorktree) MergeToBase(baseBranch string) error {
	if baseBranch == "" {
		return fmt.Errorf("no base branch specified for this session")
	}

	// Commit any uncommitted changes first
	isDirty, err := g.IsDirty()
	if err != nil {
		return fmt.Errorf("failed to check for changes: %w", err)
	}

	if isDirty {
		commitMsg := fmt.Sprintf("Auto-commit before merge to %s", baseBranch)
		if err := g.CommitChanges(commitMsg); err != nil {
			return fmt.Errorf("failed to commit changes: %w", err)
		}
	}

	// Switch to base branch in the main repo
	// Use -f to force checkout and overwrite any untracked files
	checkoutCmd := exec.Command("git", "checkout", "-f", baseBranch)
	checkoutCmd.Dir = g.repoPath
	if output, err := checkoutCmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to checkout base branch %s: %s (%w)", baseBranch, output, err)
	}

	// Clean untracked files that might conflict with merge
	cleanCmd := exec.Command("git", "clean", "-fd")
	cleanCmd.Dir = g.repoPath
	if output, err := cleanCmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to clean untracked files: %s (%w)", output, err)
	}

	// Try to pull latest changes from remote if the branch exists on remote
	// Check if remote branch exists
	remoteBranch := fmt.Sprintf("origin/%s", baseBranch)
	lsRemoteCmd := exec.Command("git", "ls-remote", "--heads", "origin", baseBranch)
	lsRemoteCmd.Dir = g.repoPath
	if output, err := lsRemoteCmd.Output(); err == nil && len(output) > 0 {
		// Remote branch exists, pull latest changes
		pullCmd := exec.Command("git", "pull", "origin", baseBranch)
		pullCmd.Dir = g.repoPath
		if output, err := pullCmd.CombinedOutput(); err != nil {
			return fmt.Errorf("failed to pull latest changes from %s: %s (%w)", remoteBranch, output, err)
		}
	}
	// If remote branch doesn't exist, skip pull and continue with local merge

	// Merge current branch into base branch
	mergeCmd := exec.Command("git", "merge", "--no-ff", g.branchName, "-m",
		fmt.Sprintf("Merge %s into %s", g.branchName, baseBranch))
	mergeCmd.Dir = g.repoPath
	output, err := mergeCmd.CombinedOutput()
	if err != nil {
		// If merge fails, try to abort
		abortCmd := exec.Command("git", "merge", "--abort")
		abortCmd.Dir = g.repoPath
		abortCmd.Run()

		return fmt.Errorf("failed to merge %s into %s: %s (%w)", g.branchName, baseBranch, output, err)
	}

	// Log successful merge for debugging
	fmt.Printf("Successfully merged %s into %s in %s\n", g.branchName, baseBranch, g.repoPath)
	fmt.Printf("Merge output: %s\n", string(output))

	return nil
}

// GetCurrentBranch returns the currently checked out branch in the main repo
func GetCurrentBranch(repoPath string) (string, error) {
	cmd := exec.Command("git", "rev-parse", "--abbrev-ref", "HEAD")
	cmd.Dir = repoPath
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("failed to get current branch: %w", err)
	}

	return strings.TrimSpace(string(output)), nil
}
