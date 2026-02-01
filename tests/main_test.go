package tests

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"testing"
	"time"

	"graphql_e2e/tests/steps"

	"github.com/cucumber/godog"
)

func TestMain(m *testing.M) {
	// 1. Build and Start the API Server
	// We'll run it directly with 'go run' to keep it simple, but building is robust.
	// Ensure we are in the project root relative to this file
	rootDir := ".." // tests/ -> root

	cmd := exec.Command("go", "run", "api/server.go")
	cmd.Dir = rootDir
	// Redirect output for debugging
	// cmd.Stdout = os.Stdout
	// cmd.Stderr = os.Stderr

	if err := cmd.Start(); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}

	// Wait for server to be ready
	time.Sleep(2 * time.Second)
	fmt.Println("Mock Server started for testing...")

	// 2. Run Tests
	opts := godog.Options{
		Format:    "pretty",
		Paths:     []string{"features"},
		Randomize: time.Now().UTC().UnixNano(), // Randomize scenario execution order
	}

	status := godog.TestSuite{
		Name:                 "graphql-e2e",
		TestSuiteInitializer: nil,
		ScenarioInitializer:  steps.InitializeScenario,
		Options:              &opts,
	}.Run()

	// 3. Cleanup
	if err := cmd.Process.Kill(); err != nil {
		log.Printf("Failed to kill server process: %v", err)
	}
	fmt.Println("Mock Server stopped.")

	if st := m.Run(); st > status {
		status = st
	}
	os.Exit(status)
}
