package steps

import (
	"fmt"
	"strings"

	"graphql_e2e/tests/support"

	"github.com/cucumber/godog"
)

type EcommerceFeature struct {
	client       *support.GraphQLClient
	lastResponse map[string]interface{}
	lastError    error
}

func (f *EcommerceFeature) theSpecificGraphQLServerIsRunning() error {
	// In a real scenario, we might check health here
	// For this setup, TestMain ensures the process is running
	healthQuery := `query { products { id } }`
	_, err := f.client.Execute(healthQuery, nil)
	if err != nil {
		return fmt.Errorf("server is not reachable: %w", err)
	}
	return nil
}

func (f *EcommerceFeature) iQueryForAvailableProducts() error {
	query := `
		query {
			products {
				id
				name
				price
			}
		}
	`
	resp, err := f.client.Execute(query, nil)
	f.lastResponse = resp
	f.lastError = err
	return nil
}

func (f *EcommerceFeature) iShouldReceiveAListOfProductsContaining(productName string) error {
	if f.lastError != nil {
		return fmt.Errorf("request failed: %w", f.lastError)
	}

	productsRaw, ok := f.lastResponse["products"]
	if !ok {
		return fmt.Errorf("response missing 'products' field")
	}

	products, ok := productsRaw.([]interface{})
	if !ok {
		return fmt.Errorf("products is not a list")
	}

	found := false
	for _, p := range products {
		pMap := p.(map[string]interface{})
		if name, ok := pMap["name"].(string); ok {
			if strings.Contains(name, productName) {
				found = true
				break
			}
		}
	}

	if !found {
		return fmt.Errorf("product '%s' not found in response: %v", productName, products)
	}
	return nil
}

func (f *EcommerceFeature) iCreateAnOrderForProduct(productID string) error {
	mutation := `
		mutation CreateOrder($ids: [ID!]!) {
			createOrder(productIds: $ids) {
				id
				total
				products {
					name
				}
			}
		}
	`
	vars := map[string]interface{}{
		"ids": []string{productID},
	}

	resp, err := f.client.Execute(mutation, vars)
	f.lastResponse = resp
	f.lastError = err
	return nil
}

func (f *EcommerceFeature) iShouldReceiveAnOrderConfirmationWithTotal(expectedTotal float64) error {
	if f.lastError != nil {
		return fmt.Errorf("request failed: %w", f.lastError)
	}

	orderRaw, ok := f.lastResponse["createOrder"]
	if !ok {
		return fmt.Errorf("response missing 'createOrder' field")
	}

	order, ok := orderRaw.(map[string]interface{})
	if !ok {
		return fmt.Errorf("createOrder is not an object")
	}

	// JSON unmarshals numbers as float64
	total, ok := order["total"].(float64)
	if !ok {
		return fmt.Errorf("total is not a number")
	}

	if total != expectedTotal {
		return fmt.Errorf("expected total %f, got %f", expectedTotal, total)
	}
	return nil
}

func InitializeScenario(ctx *godog.ScenarioContext) {
	f := &EcommerceFeature{
		client: support.NewGraphQLClient("http://localhost:8080/query"),
	}

	ctx.Step(`^the specific GraphQL server is running$`, f.theSpecificGraphQLServerIsRunning)
	ctx.Step(`^I query for available products$`, f.iQueryForAvailableProducts)
	ctx.Step(`^I should receive a list of products containing "([^"]*)"$`, f.iShouldReceiveAListOfProductsContaining)
	ctx.Step(`^I create an order for product "([^"]*)"$`, f.iCreateAnOrderForProduct)
	ctx.Step(`^I should receive an order confirmation with total (\d+\.?\d*)$`, f.iShouldReceiveAnOrderConfirmationWithTotal)
}
