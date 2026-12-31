package action

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/alex-my/helper-tools/utils"
)

func SVNUpAll(out io.Writer) error      { return svnExecute(out, "up") }
func SVNCleanupAll(out io.Writer) error { return svnExecute(out, "cleanup") }

func svnExecute(out io.Writer, operation string) error {
	pwd, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("get current directory: %w", err)
	}
	directories, err := utils.ListDirs(pwd, ".svn", 6)
	if err != nil {
		return err
	}
	if len(directories) == 0 {
		fmt.Fprintln(out, "No repositories found.")
		return nil
	}
	results := make([]Result, 0, len(directories))
	progress := utils.NewProgress(len(directories), out)
	progress.Start()
	defer progress.Finish()
	for _, directory := range directories {
		result := runCommand(directory, "svn", operation)
		results = append(results, result)
		progress.Update(filepath.Base(directory), result.Err)
	}
	return writeResults(out, results)
}
