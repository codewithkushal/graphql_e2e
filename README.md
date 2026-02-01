# GraphQL E2E Automation (PoC)

This is a **Proof of Concept (PoC)** for automating GraphQL E2E tests using **Golang** and **Cucumber (Godog)**. 

The goal is to demonstrate a standalone test architecture that can:
1.  Spin up a specific GraphQL environment (Mock or Real).
2.  Run behavior-driven scenarios (Gherkin).
3.  Report results.
4.  Eventually integrate into a larger Monorepo (e.g., Sotheby's) and CI/CD pipelines (GitHub Actions).

## 🚀 Getting Started

### Prerequisites
- **Go** (1.24+ recommended)

### Running the Tests
To run the full E2E suite, simply execute:

```bash
go test -v ./tests/...
```

**What happens:**
1.  The test runner (`TestMain`) automatically starts the mock GraphQL server (`api/server.go`) on `localhost:8080`.
2.  Godog runs the scenarios defined in `tests/features/`.
3.  The server is shut down automatically after tests complete.

## 📂 Project Structure

```text
.
├── api/                  # The Application Under Test
│   ├── schema.graphql    # GraphQL Definition (Products, Orders)
│   └── server.go         # Lightweight In-Memory GraphQL Server
├── tests/                # E2E Test Suite
│   ├── features/         # Gherkin Feature Files (The "Requirements")
│   │   └── ecommerce.feature
│   ├── steps/            # Golang Step Definitions (The "Implementation")
│   │   └── ecommerce_steps.go
│   ├── support/          # Helper utilities (GraphQL Client)
│   └── main_test.go      # Test Runner & Server Lifecycle Management
└── go.mod                # Go Dependencies
```

## 🛠 Adding New Tests

1.  **Write the Scenario**: Create or edit a `.feature` file in `tests/features/`.
    ```gherkin
    Scenario: Verify new product
      Given the specific GraphQL server is running
      When I query for product "999"
      Then I should receive an error
    ```
2.  **Implement the Steps**: Add the Go logic in `tests/steps/`.
    - Godog will complain if steps are missing and print snippets you can copy!
3.  **Run**: `go test -v ./tests/...`

## 🔮 Future Roadmap
- **Dockerization**: Containerize the server and test runner for CI execution.
- **Reporting**: Configure Godog to output `junit` or `cucumber` JSON for Slack/GitHub integration.
- **Monorepo Integration**: Move `tests` to a shared location to support multi-team usage.
- **Frontend Integration**: Explore unifying BDD scenarios to drive frontend tests.
