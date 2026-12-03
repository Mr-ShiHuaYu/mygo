// Command xp-testrunner runs every *.test.exe in a directory inside the
// Windows XP guest and writes a PASS/FAIL summary for each.
//
// Usage (inside the XP guest):
//
//	xp-testrunner.exe <tests-dir> <results-dir>
//
// It is built for windows/386 so it runs on Windows XP.
package main

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

// heavy are the suites that draw or rasterize enough to take a minute or
// more on a native machine, and far longer under emulation.
var heavy = map[string]bool{
	"root.test.exe": true,
	// cmd/mygo builds and runs the CLI against a scratch tree: minutes of
	// process spawning that the emulator stretches into ten or more.
	`cmd\mygo\cmd_mygo.test.exe`:                   true,
	`ui\ui.test.exe`:                               true,
	`internal\gpu\internal_gpu.test.exe`:           true,
	`internal\raster\internal_raster.test.exe`:      true,
	`internal\text\internal_text.test.exe`:         true,
	`ui\editor\ui_editor.test.exe`:                  true,
	`examples\confetti\examples_confetti.test.exe`:  true,
	`examples\wind\examples_wind.test.exe`:          true,
}

func main() {
	if len(os.Args) < 3 {
		fmt.Fprintln(os.Stderr, "usage: xp-testrunner <tests-dir> <results-dir>")
		os.Exit(2)
	}
	testsDir := os.Args[1]
	resultsDir := os.Args[2]
	if err := os.MkdirAll(resultsDir, 0o755); err != nil {
		fmt.Fprintf(os.Stderr, "mkdir results: %v\n", err)
		os.Exit(1)
	}

	// The binaries sit in directories named after their package, each
	// with its package's testdata: a bare test binary does not cd to the
	// package the way `go test` does, so it must run from there to find
	// its relative files.
	var bins []string
	err := filepath.WalkDir(testsDir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if !d.IsDir() && strings.HasSuffix(strings.ToLower(d.Name()), ".test.exe") {
			rel, rerr := filepath.Rel(testsDir, path)
			if rerr != nil {
				rel = d.Name()
			}
			bins = append(bins, rel)
		}
		return nil
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "walk tests dir: %v\n", err)
		os.Exit(1)
	}
	sort.Strings(bins)

	total, passed, failed := 0, 0, 0
	var failedNames []string
	summary := filepath.Join(resultsDir, "summary.txt")
	progress := filepath.Join(resultsDir, "progress.txt")
	sf, err := os.Create(summary)
	if err != nil {
		fmt.Fprintf(os.Stderr, "create summary: %v\n", err)
		os.Exit(1)
	}
	defer sf.Close()
	w := bufio.NewWriter(sf)
	defer w.Flush()

	fmt.Fprintf(w, "mygo XP test run: %d packages\n", len(bins))
	fmt.Fprintf(w, "started: %s\n\n", time.Now().Format("2006-01-02 15:04:05"))

	for _, name := range bins {
		total++
		binPath := filepath.Join(testsDir, name)
		logName := strings.TrimSuffix(filepath.Base(name), ".test.exe") + ".log"
		logPath := filepath.Join(resultsDir, logName)

		// A heartbeat the host polls: the guest has no other way to say
		// which test it is on, and TCG runs take a while.
		os.WriteFile(progress, []byte(fmt.Sprintf("%d/%d %s\npass=%d fail=%d\n",
			total, len(bins), name, passed, failed)), 0o644)

		start := time.Now()
		// The output goes straight to the log file, not through a pipe:
		// a test that leaves a grandchild behind keeps the pipe open
		// forever, and Wait would hang through every timeout.
		logFile, ferr := os.Create(logPath)
		if ferr != nil {
			fmt.Fprintf(os.Stderr, "create log %s: %v\n", logPath, ferr)
			continue
		}
		// TCG emulation runs this 15 to 30 times slower than a native
		// machine, and the drawing suites take a minute natively: they get
		// a budget that accounts for it, the rest a shorter one.
		budget := 300 * time.Second
		if heavy[name] {
			budget = 1800 * time.Second
		}
		ctx, cancel := context.WithTimeout(context.Background(), budget+60*time.Second)
		cmd := exec.CommandContext(ctx, binPath, "-test.v",
			fmt.Sprintf("-test.timeout=%ds", int(budget.Seconds())))
		cmd.Dir = filepath.Dir(binPath)
		cmd.Stdout = logFile
		cmd.Stderr = logFile
		// A test that starts instances of itself outlives a plain Kill: its
		// children hold the pipe, and Wait keeps waiting. The tree goes,
		// by taskkill, when the budget runs out.
		done := make(chan struct{})
		go func() {
			select {
			case <-ctx.Done():
				if cmd.Process != nil {
					exec.Command("taskkill", "/F", "/T", "/PID",
						strconv.Itoa(cmd.Process.Pid)).Run()
				}
			case <-done:
			}
		}()
		runErr := cmd.Run()
		close(done)
		// Read the context before cancel: canceling makes Err non-nil too.
		timedOut := ctx.Err() == context.DeadlineExceeded
		cancel()
		logFile.Close()
		elapsed := time.Since(start)
		if timedOut {
			runErr = fmt.Errorf("killed after %s", elapsed.Round(time.Second))
		}
		status := "PASS"
		if runErr != nil {
			status = "FAIL"
			failed++
			failedNames = append(failedNames, name)
		} else {
			passed++
		}
		fmt.Fprintf(w, "%-6s %-46s %8.1fs", status, name, elapsed.Seconds())
		if runErr != nil {
			fmt.Fprintf(w, "  (%v)", runErr)
		}
		fmt.Fprintln(w)
		if runErr != nil {
			// The first line that shows why, so the host can triage from
			// the summary alone.
			data, _ := os.ReadFile(logPath)
			for _, line := range strings.Split(string(data), "\n") {
				t := strings.TrimSpace(line)
				if strings.Contains(t, "FAIL") || strings.Contains(t, "panic:") ||
					strings.Contains(t, "fatal error:") || strings.Contains(t, "--- FAIL") {
					fmt.Fprintf(w, "       %s\n", t)
					break
				}
			}
		}
		w.Flush()
		fmt.Printf("%-6s %s\n", status, name)
	}

	fmt.Fprintf(w, "\nTOTAL %d  PASS %d  FAIL %d\n", total, passed, failed)
	if len(failedNames) > 0 {
		fmt.Fprintf(w, "FAILED:\n")
		for _, n := range failedNames {
			fmt.Fprintf(w, "  - %s\n", n)
		}
	}
	w.Flush()
	os.WriteFile(progress, []byte(fmt.Sprintf("done %d/%d pass=%d fail=%d\n",
		total, len(bins), passed, failed)), 0o644)

	fmt.Printf("TOTAL %d PASS %d FAIL %d\n", total, passed, failed)
	if failed > 0 {
		os.Exit(1)
	}
}
