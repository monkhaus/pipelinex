package main

import (
	"bytes"
	"cmp"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

const (
	stagesDir   = "stages"
	colorMuted  = "\033[90m"
	colorLatest = "\033[1;36m"
	colorReset  = "\033[0m"
)

type Stage struct {
	Number int
	Name   string
	Path   string
}

func main() {
	var initialInput []byte
	if len(os.Args) > 1 {
		initialInput = []byte(os.Args[1] + "\n")
	}

	if err := run(stagesDir, initialInput); err != nil {
		fmt.Fprintf(os.Stderr, "\nPipelineX halted: %v\n", err)
		os.Exit(1)
	}
}

func run(dir string, input []byte) error {
	stages, err := discoverStages(dir)
	if err != nil {
		return err
	}
	if len(stages) == 0 {
		return fmt.Errorf("no executable stages found in %q", dir)
	}

	data := input
	for i, stage := range stages {
		output, err := executeStage(stage, data)
		if err != nil {
			return fmt.Errorf("[EP %04d] %s failed: %w", stage.Number, stage.Name, err)
		}

		isLatest := i == len(stages)-1
		renderPeek(stage, output, isLatest)
		data = output
	}

	return nil
}

func discoverStages(dir string) ([]Stage, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("reading %q: %w", dir, err)
	}

	var stages []Stage
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			return nil, fmt.Errorf("stat %q: %w", entry.Name(), err)
		}
		if info.Mode()&0111 == 0 {
			continue
		}

		num, err := parseStageNumber(entry.Name())
		if err != nil {
			return nil, fmt.Errorf("invalid stage filename %q: %w", entry.Name(), err)
		}

		stages = append(stages, Stage{
			Number: num,
			Name:   entry.Name(),
			Path:   filepath.Join(dir, entry.Name()),
		})
	}

	slices.SortFunc(stages, func(a, b Stage) int {
		if c := cmp.Compare(a.Number, b.Number); c != 0 {
			return c
		}
		return cmp.Compare(a.Name, b.Name)
	})

	return stages, nil
}

func parseStageNumber(filename string) (int, error) {
	i := 0
	for i < len(filename) && filename[i] >= '0' && filename[i] <= '9' {
		i++
	}
	if i == 0 {
		return 0, fmt.Errorf("must start with a numeric episode prefix (e.g. 0001_seed.sh)")
	}
	return strconv.Atoi(filename[:i])
}

func executeStage(stage Stage, input []byte) ([]byte, error) {
	var stdout bytes.Buffer

	cmd := exec.Command(stage.Path)
	cmd.Stdin = bytes.NewReader(input)
	cmd.Stdout = &stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return nil, err
	}
	return stdout.Bytes(), nil
}

func renderPeek(stage Stage, output []byte, isLatest bool) {
	color := colorMuted
	maxLines := 3
	if isLatest {
		color = colorLatest
		maxLines = 20
	}

	if isLatest {
		fmt.Fprintf(os.Stderr, "%s========================================================================%s\n", color, colorReset)
		fmt.Fprintf(os.Stderr, "%s★ [EP %04d] %s%s\n", color, stage.Number, stage.Name, colorReset)
		fmt.Fprintf(os.Stderr, "%s========================================================================%s\n", color, colorReset)
	} else {
		fmt.Fprintf(os.Stderr, "%s[EP %04d] %s%s\n", color, stage.Number, stage.Name, colorReset)
	}

	trimmed := strings.TrimRight(string(output), "\r\n")
	if trimmed == "" {
		fmt.Fprintf(os.Stderr, "  %s└─▶ (empty stdout)%s\n\n", colorMuted, colorReset)
		return
	}

	lines := strings.Split(trimmed, "\n")
	limit := min(len(lines), maxLines)
	for _, line := range lines[:limit] {
		fmt.Fprintf(os.Stderr, "  └─▶ %s\n", line)
	}

	if len(lines) > maxLines {
		fmt.Fprintf(os.Stderr, "  %s... (%d more lines)%s\n", colorMuted, len(lines)-maxLines, colorReset)
	}
	fmt.Fprintln(os.Stderr)
}