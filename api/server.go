package main

import (
	_ "embed"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/graph-gophers/graphql-go"
	"github.com/graph-gophers/graphql-go/relay"
)

//go:embed schema.graphql
var schemaString string

// Mock Data
var products = map[string]*Product{
	"1": {ID: "1", Name: "Laptop", Price: 1200.00},
	"2": {ID: "2", Name: "Mouse", Price: 25.50},
	"3": {ID: "3", Name: "Keyboard", Price: 75.00},
}

type Product struct {
	ID    graphql.ID
	Name  string
	Price float64
}

type Order struct {
	ID       graphql.ID
	Total    float64
	Products []*Product
}

// Resolver
type Resolver struct {
	orders     map[string]*Order
	ordersLock sync.Mutex
}

func (r *Resolver) Product(args struct{ ID graphql.ID }) *Product {
	if p, ok := products[string(args.ID)]; ok {
		return p
	}
	return nil
}

func (r *Resolver) Products() []*Product {
	var list []*Product
	for _, p := range products {
		list = append(list, p)
	}
	return list
}

func (r *Resolver) CreateOrder(args struct{ ProductIds []graphql.ID }) *Order {
	r.ordersLock.Lock()
	defer r.ordersLock.Unlock()

	var orderProducts []*Product
	var total float64

	for _, id := range args.ProductIds {
		if p, ok := products[string(id)]; ok {
			orderProducts = append(orderProducts, p)
			total += p.Price
		}
	}

	orderID := fmt.Sprintf("%d", time.Now().UnixNano())
	order := &Order{
		ID:       graphql.ID(orderID),
		Total:    total,
		Products: orderProducts,
	}

	return order
}

func main() {
	opts := []graphql.SchemaOpt{graphql.UseFieldResolvers()}
	schema := graphql.MustParseSchema(schemaString, &Resolver{
		orders: make(map[string]*Order),
	}, opts...)

	http.Handle("/query", &relay.Handler{Schema: schema})

	fmt.Println("Server is running on http://localhost:8080/query")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
