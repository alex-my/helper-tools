package action

import (
	"fmt"

	"io"
	"os"
	"os/exec"
	"strings"
)

type Result struct {
	Directory string
	Output    string
	Err       error
}

func writeResults(out io.Writer, results []Result) error {
	failed := 0
	for _, result := range results {
		if result.Err == nil {
			continue
		}
		failed++
		fmt.Fprintf(out, "FAILED %s: %v\n", result.Directory, result.Err)
		if result.Output != "" {
			fmt.Fprintln(out, result.Output)
		}
	}
	if failed > 0 {
		return fmt.Errorf("%d item(s) failed", failed)
	}
	fmt.Fprintf(out, "Completed %d item(s) successfully.\n", len(results))
	return nil
}

func runCommand(directory, name string, args ...string) (result Result) {
	result.Directory = directory
	defer func() {
		if recovered := recover(); recovered != nil {
			result.Err = fmt.Errorf("command panic: %v", recovered)
		}
	}()
	command := exec.Command(name, args...)
	command.Dir = directory
	command.Env = commandEnvironment()
	output, err := command.CombinedOutput()
	result.Output = string(output)
	if err != nil {
		message := string(output)
		if message == "" {
			message = err.Error()
		}
		result.Err = fmt.Errorf("%s: %s", err, message)
	}
	return result
}
func commandEnvironment() []string {
	overrides := map[string]string{"LC_ALL": "C", "LANG": "C", "LANGUAGE": "C"}
	environment := make([]string, 0, len(os.Environ())+len(overrides))
	for _, item := range os.Environ() {
		key, _, ok := strings.Cut(item, "=")
		if !ok {
			continue
		}
		normalized := strings.ToUpper(key)
		if value, replace := overrides[normalized]; replace {
			environment = append(environment, key+"="+value)
			delete(overrides, normalized)
			continue
		}
		environment = append(environment, item)
	}
	for key, value := range overrides {
		environment = append(environment, key+"="+value)
	}
	return environment
}
