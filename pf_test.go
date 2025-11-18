package main

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

// TestMainFunction tests the main program with various inputs
func TestMainFunction(t *testing.T) {
	// Create a temporary test file
	testFile := "/tmp/test_pf.txt"
	content := "line1\nline2\nline3\nline4\nline5\n"
	if err := os.WriteFile(testFile, []byte(content), 0644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}
	defer os.Remove(testFile)

	tests := []struct {
		name           string
		args           []string
		expectedOutput string
		expectError    bool
	}{
		{
			name:           "single line",
			args:           []string{testFile, "2"},
			expectedOutput: "line2\n",
			expectError:    false,
		},
		{
			name:           "multiple lines",
			args:           []string{testFile, "1", "3", "5"},
			expectedOutput: "line1\nline3\nline5\n",
			expectError:    false,
		},
		{
			name:           "unsorted lines",
			args:           []string{testFile, "5", "2", "1"},
			expectedOutput: "line1\nline2\nline5\n",
			expectError:    false,
		},
		{
			name:           "duplicate lines",
			args:           []string{testFile, "2", "2", "3"},
			expectedOutput: "line2\nline3\n",
			expectError:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := exec.Command("go", append([]string{"run", "pf.go"}, tt.args...)...)
			output, err := cmd.CombinedOutput()

			if tt.expectError && err == nil {
				t.Errorf("expected error but got none")
			}

			if !tt.expectError && err != nil {
				t.Errorf("unexpected error: %v, output: %s", err, output)
			}

			if !tt.expectError {
				outputStr := string(output)
				// Only check stdout part (before any warnings)
				lines := strings.Split(outputStr, "\n")
				var stdoutLines []string
				for _, line := range lines {
					if !strings.HasPrefix(line, "warning:") && line != "" {
						stdoutLines = append(stdoutLines, line)
					}
				}
				actualOutput := strings.Join(stdoutLines, "\n")
				if len(stdoutLines) > 0 {
					actualOutput += "\n"
				}

				if actualOutput != tt.expectedOutput {
					t.Errorf("expected output %q, got %q", tt.expectedOutput, actualOutput)
				}
			}
		})
	}
}

// TestInvalidInputs tests error handling
func TestInvalidInputs(t *testing.T) {
	testFile := "/tmp/test_pf2.txt"
	content := "line1\nline2\n"
	if err := os.WriteFile(testFile, []byte(content), 0644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}
	defer os.Remove(testFile)

	tests := []struct {
		name string
		args []string
	}{
		{
			name: "invalid line number",
			args: []string{testFile, "abc"},
		},
		{
			name: "negative line number",
			args: []string{testFile, "-1"},
		},
		{
			name: "zero line number",
			args: []string{testFile, "0"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := exec.Command("go", append([]string{"run", "pf.go"}, tt.args...)...)
			err := cmd.Run()

			if err == nil {
				t.Errorf("expected error but got none")
			}
		})
	}
}

// TestNonExistentFile tests handling of non-existent files
func TestNonExistentFile(t *testing.T) {
	cmd := exec.Command("go", "run", "pf.go", "/nonexistent/file.txt", "1")
	err := cmd.Run()

	if err == nil {
		t.Errorf("expected error for non-existent file but got none")
	}
}

// TestNoArguments tests error handling when no arguments are provided
func TestNoArguments(t *testing.T) {
	tests := []struct {
		name string
		args []string
	}{
		{
			name: "no arguments",
			args: []string{},
		},
		{
			name: "only filename",
			args: []string{"somefile.txt"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := exec.Command("go", append([]string{"run", "pf.go"}, tt.args...)...)
			err := cmd.Run()

			if err == nil {
				t.Errorf("expected error but got none")
			}
		})
	}
}

// TestDuplicateWarnings tests that duplicate line numbers produce only one warning
func TestDuplicateWarnings(t *testing.T) {
	testFile := "/tmp/test_pf_warnings.txt"
	content := "line1\nline2\nline3\n"
	if err := os.WriteFile(testFile, []byte(content), 0644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}
	defer os.Remove(testFile)

	// Request line 100 three times (it doesn't exist in the file)
	cmd := exec.Command("go", "run", "pf.go", testFile, "100", "100", "100")
	output, _ := cmd.CombinedOutput()

	outputStr := string(output)
	warningCount := strings.Count(outputStr, "warning: line 100 not found")

	if warningCount != 1 {
		t.Errorf("expected 1 warning for duplicate line number, got %d\nOutput: %s", warningCount, outputStr)
	}

	// Test with multiple duplicate missing lines
	cmd = exec.Command("go", "run", "pf.go", testFile, "50", "50", "100", "100", "100")
	output, _ = cmd.CombinedOutput()
	outputStr = string(output)

	warning50Count := strings.Count(outputStr, "warning: line 50 not found")
	warning100Count := strings.Count(outputStr, "warning: line 100 not found")

	if warning50Count != 1 {
		t.Errorf("expected 1 warning for line 50, got %d", warning50Count)
	}
	if warning100Count != 1 {
		t.Errorf("expected 1 warning for line 100, got %d", warning100Count)
	}
}
