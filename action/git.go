package action

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/alex-my/helper-tools/utils"
)

const maxSearchDepth = 6

func repositories(marker string) ([]string, error) {
	pwd, err := os.Getwd()
	if err != nil {
		return nil, fmt.Errorf("get current directory: %w", err)
	}
	return utils.ListDirs(pwd, marker, maxSearchDepth)
}

func runInDirectories(directories []string, out io.Writer, name string, args ...string) []Result {
	results := make([]Result, 0, len(directories))
	progress := utils.NewProgress(len(directories), out)
	progress.Start()
	defer progress.Finish()
	for _, directory := range directories {
		result := runCommand(directory, name, args...)
		results = append(results, result)
		progress.Update(filepath.Base(directory), result.Err)
	}
	return results
}
func runAll(out io.Writer, marker, name string, args ...string) error {
	directories, err := repositories(marker)
	if err != nil {
		return err
	}
	if len(directories) == 0 {
		fmt.Fprintln(out, "No repositories found.")
		return nil
	}
	return writeResults(out, runInDirectories(directories, out, name, args...))
}

func GitPullAll(out io.Writer) error { return runAll(out, ".git", "git", "pull") }
func GitPushAll(out io.Writer) error { return runAll(out, ".git", "git", "push") }

func GitSetRemoteURL(out io.Writer, targetURL string) error {
	if targetURL == "" {
		return errors.New("target Git URL cannot be empty")
	}
	directories, err := repositories(".git")
	if err != nil {
		return err
	}
	if len(directories) == 0 {
		fmt.Fprintln(out, "No repositories found.")
		return nil
	}
	return writeResults(out, runInDirectories(directories, out, "git", "remote", "set-url", "origin", targetURL))
}
