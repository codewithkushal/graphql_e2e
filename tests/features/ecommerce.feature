Feature: E-commerce GraphQL API
  As a customer
  I want to browse products and place orders
  So that I can purchase items

  Scenario: Browse products
    Given the specific GraphQL server is running
    When I query for available products
    Then I should receive a list of products containing "Laptop"

  Scenario: Place an order
    Given the specific GraphQL server is running
    When I create an order for product "1"
    Then I should receive an order confirmation with total 1200.00
