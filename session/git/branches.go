package git

import (
	"fmt"
	"strings"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
)

// BranchInfo represents information about a git branch
type BranchInfo struct {
	Name     string
	IsRemote bool
	FullName string
}

// GetBranches returns a list of all available branches (local and remote)
func GetBranches(repoPath string) ([]BranchInfo, error) {
	repo, err := git.PlainOpen(repoPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open repository: %w", err)
	}

	var branches []BranchInfo

	// Get all references
	refs, err := repo.References()
	if err != nil {
		return nil, fmt.Errorf("failed to get references: %w", err)
	}

	// Iterate through all references
	err = refs.ForEach(func(ref *plumbing.Reference) error {
		refName := ref.Name().String()

		// Local branches
		if ref.Name().IsBranch() {
			branchName := ref.Name().Short()
			branches = append(branches, BranchInfo{
				Name:     branchName,
				IsRemote: false,
				FullName: refName,
			})
		}

		// Remote branches
		if ref.Name().IsRemote() {
			// Extract branch name from refs/remotes/origin/branch-name
			parts := strings.Split(refName, "/")
			if len(parts) >= 4 && parts[2] == "origin" {
				branchName := strings.Join(parts[3:], "/")
				// Skip HEAD reference
				if branchName != "HEAD" {
					branches = append(branches, BranchInfo{
						Name:     branchName,
						IsRemote: true,
						FullName: refName,
					})
				}
			}
		}

		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to iterate references: %w", err)
	}

	return branches, nil
}

// GetLocalBranches returns a list of local branches only
func GetLocalBranches(repoPath string) ([]BranchInfo, error) {
	allBranches, err := GetBranches(repoPath)
	if err != nil {
		return nil, err
	}

	var localBranches []BranchInfo
	for _, branch := range allBranches {
		if !branch.IsRemote {
			localBranches = append(localBranches, branch)
		}
	}

	return localBranches, nil
}

// GetRemoteBranches returns a list of remote branches only
func GetRemoteBranches(repoPath string) ([]BranchInfo, error) {
	allBranches, err := GetBranches(repoPath)
	if err != nil {
		return nil, err
	}

	var remoteBranches []BranchInfo
	for _, branch := range allBranches {
		if branch.IsRemote {
			remoteBranches = append(remoteBranches, branch)
		}
	}

	return remoteBranches, nil
}

// GetDefaultBranch returns the default branch name (usually main or master)
func GetDefaultBranch(repoPath string) string {
	repo, err := git.PlainOpen(repoPath)
	if err != nil {
		return "main"
	}

	// Try to get HEAD reference from origin
	ref, err := repo.Reference(plumbing.NewRemoteReferenceName("origin", "HEAD"), true)
	if err == nil {
		// Extract branch name from the reference
		if ref.Target().IsBranch() {
			return ref.Target().Short()
		}
	}

	// Fallback: check if main or master exists locally
	for _, branch := range []string{"main", "master"} {
		_, err := repo.Reference(plumbing.NewBranchReferenceName(branch), false)
		if err == nil {
			return branch
		}
	}

	// Last resort: return main as default
	return "main"
}
