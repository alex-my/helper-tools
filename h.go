package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/alex-my/helper-tools/action"
)

type command struct {
	name, usage string
	run         func(io.Writer, []string) error
}

var commands = []command{
	{"pwd", "show current path", func(out io.Writer, _ []string) error { return action.PWD(out) }},
	{"gpa", "git pull in all repositories", func(out io.Writer, _ []string) error { return action.GitPullAll(out) }},
	{"gitpullall", "git pull in all repositories", func(out io.Writer, _ []string) error { return action.GitPullAll(out) }},
	{"gitpushall", "git push in all repositories", func(out io.Writer, _ []string) error { return action.GitPushAll(out) }},
	{"gsru", "set origin URL in all repositories", func(out io.Writer, args []string) error {
		url, err := targetURL(args)
		if err != nil {
			return err
		}
		return action.GitSetRemoteURL(out, url)
	}},
	{"gitsetremoteurl", "set origin URL in all repositories", func(out io.Writer, args []string) error {
		url, err := targetURL(args)
		if err != nil {
			return err
		}
		return action.GitSetRemoteURL(out, url)
	}},
	{"sua", "svn up in all repositories", func(out io.Writer, _ []string) error { return action.SVNUpAll(out) }},
	{"svnupall", "svn up in all repositories", func(out io.Writer, _ []string) error { return action.SVNUpAll(out) }},
	{"sca", "svn cleanup in all repositories", func(out io.Writer, _ []string) error { return action.SVNCleanupAll(out) }},
	{"svncleanupall", "svn cleanup in all repositories", func(out io.Writer, _ []string) error { return action.SVNCleanupAll(out) }},
}

func main() {
	if len(os.Args) == 1 {
		if err := interactive(os.Stdin, os.Stdout); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func targetURL(args []string) (string, error) {
	if len(args) == 1 && strings.HasPrefix(args[0], "-url=") {
		return strings.TrimPrefix(args[0], "-url="), nil
	}
	if len(args) == 2 && args[0] == "-url" {
		return args[1], nil
	}
	if len(args) == 1 && args[0] != "" {
		return args[0], nil
	}
	return "", errors.New("a target Git URL is required")
}
func run(args []string, out io.Writer) error {
	if args[0] == "-v" || args[0] == "--version" {
		fmt.Fprintln(out, version)
		return nil
	}
	if args[0] == "-h" || args[0] == "--help" {
		printHelp(out)
		return nil
	}
	name := strings.ToLower(args[0])
	for _, item := range commands {
		if item.name == name {
			return item.run(out, args[1:])
		}
	}
	return fmt.Errorf("unknown command %q, use h --help", args[0])
}
func interactive(in io.Reader, out io.Writer) error {
	reader := bufio.NewReader(in)
	menu := []command{commands[0], commands[1], commands[3], commands[4], commands[6], commands[8]}
	for {
		fmt.Fprintln(out, "\nhelper-tools")
		for i, item := range menu {
			fmt.Fprintf(out, "%d. %-12s %s\n", i+1, item.name, item.usage)
		}
		fmt.Fprintln(out, "q. quit")
		fmt.Fprint(out, "Select: ")
		input, err := reader.ReadString('\n')
		if err != nil && len(input) == 0 {
			return nil
		}
		input = strings.TrimSpace(input)
		if strings.EqualFold(input, "q") {
			return nil
		}
		var index int
		if _, err := fmt.Sscanf(input, "%d", &index); err != nil || index < 1 || index > len(menu) {
			fmt.Fprintln(out, "Invalid selection")
			continue
		}
		selected := menu[index-1]
		var args []string
		if selected.name == "gsru" {
			fmt.Fprint(out, "Target Git URL: ")
			url, _ := reader.ReadString('\n')
			args = []string{strings.TrimSpace(url)}
		}
		if err := selected.run(out, args); err != nil {
			fmt.Fprintln(out, "error:", err)
		}
	}
}
func printHelp(out io.Writer) {
	fmt.Fprintln(out, "Usage: h <command> [arguments]")
	fmt.Fprintln(out, "Run without arguments to open the interactive menu")
	for _, item := range []command{commands[0], commands[1], commands[3], commands[4], commands[6], commands[8]} {
		fmt.Fprintf(out, "  %-16s %s\n", item.name, item.usage)
	}
}
