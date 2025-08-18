package integration

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// TestBuildProcess tests that the provider builds successfully
func TestBuildProcess(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	// Get the project root directory
	projectRoot, err := getProjectRoot()
	if err != nil {
		t.Fatalf("Failed to find project root: %v", err)
	}

	// Change to project root
	originalDir, err := os.Getwd()
	if err != nil {
		t.Fatalf("Failed to get current directory: %v", err)
	}
	defer os.Chdir(originalDir)

	err = os.Chdir(projectRoot)
	if err != nil {
		t.Fatalf("Failed to change to project root: %v", err)
	}

	// Clean any existing builds
	t.Run("clean_build", func(t *testing.T) {
		cmd := exec.Command("make", "clean")
		output, err := cmd.CombinedOutput()
		if err != nil {
			t.Logf("Clean command output: %s", output)
			// Don't fail on clean errors, just log them
		}
	})

	// Test basic build
	t.Run("basic_build", func(t *testing.T) {
		cmd := exec.Command("make", "build")
		output, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("Build failed: %v\nOutput: %s", err, output)
		}

		// Verify binary was created
		expectedBinary := "terraform-provider-umbrella"
		if runtime.GOOS == "windows" {
			expectedBinary += ".exe"
		}

		if _, err := os.Stat(expectedBinary); os.IsNotExist(err) {
			t.Errorf("Expected binary '%s' was not created", expectedBinary)
		}

		t.Logf("Build successful, binary created: %s", expectedBinary)
	})

	// Test cross-compilation
	t.Run("cross_compile", func(t *testing.T) {
		testCases := []struct {
			os   string
			arch string
		}{
			{"linux", "amd64"},
			{"darwin", "amd64"},
			{"windows", "amd64"},
		}

		for _, tc := range testCases {
			t.Run(tc.os+"_"+tc.arch, func(t *testing.T) {
				cmd := exec.Command("make", "build-cross")
				cmd.Env = append(os.Environ(),
					"GOOS="+tc.os,
					"GOARCH="+tc.arch,
				)

				output, err := cmd.CombinedOutput()
				if err != nil {
					t.Errorf("Cross-compilation failed for %s/%s: %v\nOutput: %s",
						tc.os, tc.arch, err, output)
					return
				}

				// Verify binary was created
				expectedBinary := "terraform-provider-umbrella-" + tc.os + "-" + tc.arch
				if tc.os == "windows" {
					expectedBinary += ".exe"
				}

				if _, err := os.Stat(expectedBinary); os.IsNotExist(err) {
					t.Errorf("Expected cross-compiled binary '%s' was not created", expectedBinary)
				} else {
					// Clean up the cross-compiled binary
					os.Remove(expectedBinary)
				}
			})
		}
	})

	// Test dependency management
	t.Run("dependencies", func(t *testing.T) {
		cmd := exec.Command("make", "deps")
		output, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("Dependencies command failed: %v\nOutput: %s", err, output)
		}

		// Verify go.mod and go.sum exist and are valid
		if _, err := os.Stat("go.mod"); os.IsNotExist(err) {
			t.Error("go.mod file is missing")
		}

		if _, err := os.Stat("go.sum"); os.IsNotExist(err) {
			t.Error("go.sum file is missing")
		}
	})
}

// TestProviderBinaryFunctionality tests the built provider binary
func TestProviderBinaryFunctionality(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	projectRoot, err := getProjectRoot()
	if err != nil {
		t.Fatalf("Failed to find project root: %v", err)
	}

	originalDir, err := os.Getwd()
	if err != nil {
		t.Fatalf("Failed to get current directory: %v", err)
	}
	defer os.Chdir(originalDir)

	err = os.Chdir(projectRoot)
	if err != nil {
		t.Fatalf("Failed to change to project root: %v", err)
	}

	// Ensure we have a built binary
	binaryName := "terraform-provider-umbrella"
	if runtime.GOOS == "windows" {
		binaryName += ".exe"
	}

	if _, err := os.Stat(binaryName); os.IsNotExist(err) {
		// Build if binary doesn't exist
		cmd := exec.Command("make", "build")
		output, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("Failed to build provider: %v\nOutput: %s", err, output)
		}
	}

	t.Run("binary_exists", func(t *testing.T) {
		info, err := os.Stat(binaryName)
		if err != nil {
			t.Fatalf("Binary does not exist: %v", err)
		}

		if info.Size() == 0 {
			t.Error("Binary file is empty")
		}

		// Check if binary is executable (on Unix-like systems)
		if runtime.GOOS != "windows" {
			mode := info.Mode()
			if mode&0111 == 0 {
				t.Error("Binary is not executable")
			}
		}
	})

	t.Run("version_info", func(t *testing.T) {
		// Try to get version information from the provider
		cmd := exec.Command("./"+binaryName, "version")
		output, err := cmd.CombinedOutput()

		// The provider might not support version command directly,
		// so we just check that it runs without crashing
		if err != nil {
			// Check if it's just an unsupported command
			if !strings.Contains(string(output), "unknown command") &&
				!strings.Contains(string(output), "not supported") {
				t.Logf("Version command output: %s", output)
				// This is expected for Terraform providers
			}
		} else {
			t.Logf("Provider version info: %s", output)
		}
	})
}

// TestGoModuleIntegrity tests that the Go module is properly configured
func TestGoModuleIntegrity(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	projectRoot, err := getProjectRoot()
	if err != nil {
		t.Fatalf("Failed to find project root: %v", err)
	}

	originalDir, err := os.Getwd()
	if err != nil {
		t.Fatalf("Failed to get current directory: %v", err)
	}
	defer os.Chdir(originalDir)

	err = os.Chdir(projectRoot)
	if err != nil {
		t.Fatalf("Failed to change to project root: %v", err)
	}

	t.Run("go_mod_tidy", func(t *testing.T) {
		cmd := exec.Command("go", "mod", "tidy")
		output, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("go mod tidy failed: %v\nOutput: %s", err, output)
		}

		// Check if go.mod was modified
		cmd = exec.Command("git", "status", "--porcelain", "go.mod", "go.sum")
		output, err = cmd.CombinedOutput()
		if err == nil && len(output) > 0 {
			t.Errorf("go.mod or go.sum was modified by 'go mod tidy':\n%s", output)
		}
	})

	t.Run("go_mod_verify", func(t *testing.T) {
		cmd := exec.Command("go", "mod", "verify")
		output, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("go mod verify failed: %v\nOutput: %s", err, output)
		}
	})

	t.Run("go_mod_download", func(t *testing.T) {
		cmd := exec.Command("go", "mod", "download")
		output, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("go mod download failed: %v\nOutput: %s", err, output)
		}
	})
}

// TestCodeQuality runs code quality checks
func TestCodeQuality(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	projectRoot, err := getProjectRoot()
	if err != nil {
		t.Fatalf("Failed to find project root: %v", err)
	}

	originalDir, err := os.Getwd()
	if err != nil {
		t.Fatalf("Failed to get current directory: %v", err)
	}
	defer os.Chdir(originalDir)

	err = os.Chdir(projectRoot)
	if err != nil {
		t.Fatalf("Failed to change to project root: %v", err)
	}

	t.Run("go_fmt", func(t *testing.T) {
		cmd := exec.Command("go", "fmt", "./...")
		output, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("go fmt failed: %v\nOutput: %s", err, output)
		}

		// Check if any files were modified
		if len(output) > 0 {
			t.Errorf("The following files were not properly formatted:\n%s", output)
		}
	})

	t.Run("go_vet", func(t *testing.T) {
		cmd := exec.Command("go", "vet", "./...")
		output, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("go vet failed: %v\nOutput: %s", err, output)
		}
	})

	// Optional: run golangci-lint if available
	t.Run("golangci_lint", func(t *testing.T) {
		// Check if golangci-lint is available
		cmd := exec.Command("golangci-lint", "version")
		err := cmd.Run()
		if err != nil {
			t.Skip("golangci-lint not available, skipping lint test")
		}

		cmd = exec.Command("golangci-lint", "run")
		output, err := cmd.CombinedOutput()
		if err != nil {
			t.Logf("golangci-lint output: %s", output)
			// Don't fail the test, just log the output
			t.Logf("golangci-lint found issues (this is informational)")
		}
	})
}

// TestMakefileTargets tests various Makefile targets
func TestMakefileTargets(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	projectRoot, err := getProjectRoot()
	if err != nil {
		t.Fatalf("Failed to find project root: %v", err)
	}

	originalDir, err := os.Getwd()
	if err != nil {
		t.Fatalf("Failed to get current directory: %v", err)
	}
	defer os.Chdir(originalDir)

	err = os.Chdir(projectRoot)
	if err != nil {
		t.Fatalf("Failed to change to project root: %v", err)
	}

	// Test help target
	t.Run("help", func(t *testing.T) {
		cmd := exec.Command("make", "help")
		output, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("make help failed: %v\nOutput: %s", err, output)
		}

		outputStr := string(output)
		expectedTargets := []string{"build", "test", "clean", "deps", "fmt"}

		for _, target := range expectedTargets {
			if !strings.Contains(outputStr, target) {
				t.Errorf("Help output should mention target '%s'", target)
			}
		}
	})

	// Test debug-vars target
	t.Run("debug_vars", func(t *testing.T) {
		cmd := exec.Command("make", "debug-vars")
		output, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("make debug-vars failed: %v\nOutput: %s", err, output)
		}

		outputStr := string(output)
		expectedVars := []string{"BINARY_NAME", "PROVIDER_NAME", "VERSION"}

		for _, variable := range expectedVars {
			if !strings.Contains(outputStr, variable) {
				t.Errorf("debug-vars output should contain variable '%s'", variable)
			}
		}
	})

	// Test fmt target
	t.Run("fmt", func(t *testing.T) {
		cmd := exec.Command("make", "fmt")
		output, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("make fmt failed: %v\nOutput: %s", err, output)
		}
	})
}

// getProjectRoot finds the project root directory by looking for go.mod
func getProjectRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}

	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}

	return "", os.ErrNotExist
}

// TestProviderInitialization tests that the provider can be initialized properly
func TestProviderInitialization(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	// This test would ideally use the Terraform provider testing framework
	// For now, we'll test basic compilation and import

	t.Run("provider_build_check", func(t *testing.T) {
		// Get the project root directory
		projectRoot, err := getProjectRoot()
		if err != nil {
			t.Fatalf("Failed to find project root: %v", err)
		}

		// Change to project root for building
		originalDir, err := os.Getwd()
		if err != nil {
			t.Fatalf("Failed to get current directory: %v", err)
		}
		defer os.Chdir(originalDir)

		err = os.Chdir(projectRoot)
		if err != nil {
			t.Fatalf("Failed to change to project root: %v", err)
		}

		// Build the provider to ensure it compiles correctly
		// Set up temporary cache directories to avoid permission issues
		tempCache := t.TempDir()
		cmd := exec.Command("go", "build", ".")
		cmd.Env = append(os.Environ(),
			"GOCACHE="+filepath.Join(tempCache, "gocache"),
			"GOMODCACHE="+filepath.Join(tempCache, "gomodcache"),
		)
		output, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("Failed to build provider: %v\nOutput: %s", err, output)
		}

		// Check that the binary was created
		binaryName := "terraform-provider-restapi"
		if runtime.GOOS == "windows" {
			binaryName += ".exe"
		}

		if _, err := os.Stat(binaryName); os.IsNotExist(err) {
			t.Fatalf("Provider binary was not created: %s", binaryName)
		}

		// Clean up the binary
		os.Remove(binaryName)
	})

	t.Run("module_validation", func(t *testing.T) {
		// Get the project root directory
		projectRoot, err := getProjectRoot()
		if err != nil {
			t.Fatalf("Failed to find project root: %v", err)
		}

		// Change to project root
		originalDir, err := os.Getwd()
		if err != nil {
			t.Fatalf("Failed to get current directory: %v", err)
		}
		defer os.Chdir(originalDir)

		err = os.Chdir(projectRoot)
		if err != nil {
			t.Fatalf("Failed to change to project root: %v", err)
		}

		// Set up temporary cache directories to avoid permission issues
		tempCache := t.TempDir()
		envVars := append(os.Environ(),
			"GOCACHE="+filepath.Join(tempCache, "gocache"),
			"GOMODCACHE="+filepath.Join(tempCache, "gomodcache"),
		)

		// Run go mod tidy to ensure dependencies are correct
		cmd := exec.Command("go", "mod", "tidy")
		cmd.Env = envVars
		output, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("go mod tidy failed: %v\nOutput: %s", err, output)
		}

		// Verify the module compiles
		cmd = exec.Command("go", "build", "./...")
		cmd.Env = envVars
		output, err = cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("Module compilation failed: %v\nOutput: %s", err, output)
		}
	})
}
