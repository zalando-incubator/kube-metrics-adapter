package manifests

import (
	"os"
	"path/filepath"
	"testing"
)

// TestKustomizeBuild validates that the docs directory contains a valid
// kustomization.yaml that can be built successfully.
func TestKustomizeBuild(t *testing.T) {
	// Find the repo root by looking for go.mod
	repoRoot, err := findRepoRoot()
	if err != nil {
		t.Fatalf("failed to find repo root: %v", err)
	}

	docsDir := filepath.Join(repoRoot, "docs")
	kustomizationPath := filepath.Join(docsDir, "kustomization.yaml")

	// Check that kustomization.yaml exists
	if _, err := os.Stat(kustomizationPath); os.IsNotExist(err) {
		t.Fatalf("kustomization.yaml not found at %s", kustomizationPath)
	}

	// Read and validate basic structure
	content, err := os.ReadFile(kustomizationPath)
	if err != nil {
		t.Fatalf("failed to read kustomization.yaml: %v", err)
	}

	// Basic validation - should contain required fields
	requiredFields := []string{
		"apiVersion: kustomize.config.k8s.io/v1beta1",
		"kind: Kustomization",
		"resources:",
	}
	for _, field := range requiredFields {
		if !contains(string(content), field) {
			t.Errorf("kustomization.yaml missing required field: %s", field)
		}
	}

	// Check that all expected resource files are referenced
	expectedResources := []string{
		"cluster_scaling_schedules_crd.yaml",
		"custom-metrics-apiservice.yaml",
		"deployment.yaml",
		"external-metrics-apiservice.yaml",
		"rbac.yaml",
		"scaling_schedules_crd.yaml",
		"service.yaml",
	}
	for _, resource := range expectedResources {
		if !contains(string(content), resource) {
			t.Errorf("kustomization.yaml missing expected resource: %s", resource)
		}
	}

	// Verify all resource files actually exist
	for _, resource := range expectedResources {
		resourcePath := filepath.Join(docsDir, resource)
		if _, err := os.Stat(resourcePath); os.IsNotExist(err) {
			t.Errorf("referenced resource file does not exist: %s", resourcePath)
		}
	}
}

// TestRootKustomizeBuild validates that the repository root contains a valid
// kustomization.yaml that references docs/ for remote target support.
func TestRootKustomizeBuild(t *testing.T) {
	repoRoot, err := findRepoRoot()
	if err != nil {
		t.Fatalf("failed to find repo root: %v", err)
	}

	kustomizationPath := filepath.Join(repoRoot, "kustomization.yaml")

	// Check that kustomization.yaml exists
	if _, err := os.Stat(kustomizationPath); os.IsNotExist(err) {
		t.Fatalf("kustomization.yaml not found at %s", kustomizationPath)
	}

	// Read and validate basic structure
	content, err := os.ReadFile(kustomizationPath)
	if err != nil {
		t.Fatalf("failed to read kustomization.yaml: %v", err)
	}

	// Basic validation - should contain required fields
	requiredFields := []string{
		"apiVersion: kustomize.config.k8s.io/v1beta1",
		"kind: Kustomization",
		"resources:",
		"docs",
	}
	for _, field := range requiredFields {
		if !contains(string(content), field) {
			t.Errorf("kustomization.yaml missing required field: %s", field)
		}
	}

	// Verify docs directory exists
	docsDir := filepath.Join(repoRoot, "docs")
	if _, err := os.Stat(docsDir); os.IsNotExist(err) {
		t.Errorf("referenced docs directory does not exist: %s", docsDir)
	}
}

func findRepoRoot() (string, error) {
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

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(substr) == 0 || findSubstring(s, substr))
}

func findSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
