package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "check: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("check: all checks passed")
}

func run() error {
	if version := runtime.Version(); version != "go1.23.4" {
		return fmt.Errorf("Go version is %s, want go1.23.4", version)
	}
	if err := checkFormat(); err != nil {
		return err
	}
	if err := runCommand("go", "vet", "./..."); err != nil {
		return err
	}
	if err := runCommand("go", "test", "-count=1", "./..."); err != nil {
		return err
	}
	return runCommand("go", "run", "./cmd/skillcheck", "./skills/issue-creation/SKILL.md")
}

func checkFormat() error {
	gofmt := "gofmt"
	if runtime.GOROOT() != "" {
		candidate := filepath.Join(runtime.GOROOT(), "bin", "gofmt")
		if runtime.GOOS == "windows" {
			candidate += ".exe"
		}
		if _, err := os.Stat(candidate); err == nil {
			gofmt = candidate
		}
	}

	fmt.Println("==> gofmt -l .")
	cmd := exec.Command(gofmt, "-l", ".")
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("gofmt failed: %w: %s", err, strings.TrimSpace(stderr.String()))
	}
	if unformatted := strings.TrimSpace(stdout.String()); unformatted != "" {
		return fmt.Errorf("unformatted Go files:\n%s", unformatted)
	}
	return nil
}

func runCommand(name string, args ...string) error {
	fmt.Printf("==> %s %s\n", name, strings.Join(args, " "))
	cmd := exec.Command(name, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%s %s failed: %w", name, strings.Join(args, " "), err)
	}
	return nil
}
