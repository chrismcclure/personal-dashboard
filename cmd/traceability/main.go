package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"personal-dashboard/internal/traceability"
)

func main() {
	if len(os.Args) < 2 {
		usage(os.Stderr)
		os.Exit(2)
	}
	switch os.Args[1] {
	case "check":
		os.Exit(runCheck(os.Args[2:]))
	case "report":
		os.Exit(runReport(os.Args[2:]))
	default:
		usage(os.Stderr)
		os.Exit(2)
	}
}

func runCheck(args []string) int {
	root := flags(args, "")
	result, err := traceability.Check(root, traceability.DefaultOptions())
	if err != nil {
		fmt.Fprintf(os.Stderr, "traceability: %v\n", err)
		return 2
	}
	printIssues(result)
	if result.Failing() {
		return 1
	}
	fmt.Printf("traceability check ok (%d requirements)\n", len(result.Requirements))
	return 0
}

func runReport(args []string) int {
	fs := flag.NewFlagSet("report", flag.ContinueOnError)
	root := fs.String("root", ".", "repository root")
	out := fs.String("o", "docs/traceability/report.md", "report path, relative to root")
	fs.SetOutput(io.Discard)
	if err := fs.Parse(args); err != nil {
		usage(os.Stderr)
		return 2
	}
	result, err := traceability.Check(*root, traceability.DefaultOptions())
	if err != nil {
		fmt.Fprintf(os.Stderr, "traceability: %v\n", err)
		return 2
	}
	body := traceability.Report(result, *out)
	path := *out
	if !strings.HasPrefix(path, "/") {
		path = *root + "/" + path
	}
	if err := os.MkdirAll(dirOf(path), 0o755); err != nil {
		fmt.Fprintf(os.Stderr, "traceability: %v\n", err)
		return 2
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		fmt.Fprintf(os.Stderr, "traceability: %v\n", err)
		return 2
	}
	fmt.Printf("wrote %s\n", path)
	printIssues(result)
	if result.Failing() {
		return 1
	}
	return 0
}

func flags(args []string, _ string) string {
	fs := flag.NewFlagSet("check", flag.ContinueOnError)
	root := fs.String("root", ".", "repository root")
	fs.SetOutput(io.Discard)
	if err := fs.Parse(args); err != nil {
		usage(os.Stderr)
		os.Exit(2)
	}
	return *root
}

func printIssues(result traceability.Result) {
	for _, issue := range result.Issues {
		level := "report"
		if issue.Fail {
			level = "fail"
		}
		where := ""
		if issue.File != "" {
			where = fmt.Sprintf(" %s:%d", issue.File, issue.Line)
		}
		fmt.Fprintf(os.Stderr, "%s%s: %s\n", level, where, issue.Message)
	}
}

func dirOf(path string) string {
	i := strings.LastIndex(path, "/")
	if i < 0 {
		return "."
	}
	return path[:i]
}

func usage(w io.Writer) {
	fmt.Fprintf(w, "usage: traceability check [-root .]\n       traceability report [-root .] [-o docs/traceability/report.md]\n")
}
