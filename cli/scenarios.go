package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"net/http"
	"slices"
	"strings"
)

// Request is one request a scenario sends.
type Request struct {
	Method  string
	Path    string
	Body    []byte
	Inertia bool // send X-Inertia + the app's version: the JSON page an Inertia visit gets
	Expect  int  // the status code that counts as success
}

// Scenario produces the next request for a client from its own deterministic random source.
type Scenario struct {
	Name        string
	Description string
	Next        func(r *rand.Rand) Request
}

var searchWords = []string{"Ultra", "Classic", "Smart", "Eco", "Pro", "Mini", "Max", "Fresh", "Prime", "Urban",
	"Royal", "Swift", "Bright", "Pure", "Nova", "Solid", "Lunar", "Coral", "Amber", "Arctic"}

const (
	products  = 50_000
	customers = 200_000
	orders    = 1_000_000
)

func page(path string) Request {
	return Request{Method: http.MethodGet, Path: path, Inertia: true, Expect: 200}
}

func newOrder(r *rand.Rand) Request {
	n := 1 + r.IntN(5)
	items := make([]map[string]int, n)
	for i := range items {
		items[i] = map[string]int{"product_id": 1 + r.IntN(products), "quantity": 1 + r.IntN(5)}
	}
	body, _ := json.Marshal(map[string]any{"customer_id": 1 + r.IntN(customers), "items": items})
	return Request{Method: http.MethodPost, Path: "/api/orders", Body: body, Expect: 201}
}

var allScenarios = []Scenario{
	{"up", "GET /up: plain text, no database (framework and network floor)",
		func(*rand.Rand) Request { return Request{Method: http.MethodGet, Path: "/up", Expect: 200} }},
	{"dashboard", "Inertia page: 2 COUNT(*) + latest 10 orders joined to customers",
		func(*rand.Rand) Request { return page("/") }},
	{"products", "Inertia page: products page N of 2,000 (OFFSET pagination + COUNT)",
		func(r *rand.Rand) Request { return page(fmt.Sprintf("/products?page=%d", 1+r.IntN(2000))) }},
	{"search", "Inertia page: name prefix search, page 1–10",
		func(r *rand.Rand) Request {
			return page(fmt.Sprintf("/products?q=%s&page=%d", searchWords[r.IntN(len(searchWords))], 1+r.IntN(10)))
		}},
	{"order", "Inertia page: one order with customer and items (3 indexed queries)",
		func(r *rand.Rand) Request { return page(fmt.Sprintf("/orders/%d", 1+r.IntN(orders))) }},
	{"order_html", "First visit: the full HTML page of an order (Inertia root + Vite tags)",
		func(r *rand.Rand) Request {
			return Request{Method: http.MethodGet, Path: fmt.Sprintf("/orders/%d", 1+r.IntN(orders)), Expect: 200}
		}},
	{"sales", "Inertia page: revenue per day for 7–90 days (GROUP BY over orders)",
		func(r *rand.Rand) Request {
			return page(fmt.Sprintf("/reports/sales?days=%d", []int{7, 30, 90}[r.IntN(3)]))
		}},
	{"customer", "JSON API: a customer with order count and lifetime value",
		func(r *rand.Rand) Request {
			return Request{Method: http.MethodGet, Path: fmt.Sprintf("/api/customers/%d", 1+r.IntN(customers)), Expect: 200}
		}},
	{"create_order", "JSON API: POST an order with 1–5 items in a transaction (writes)", newOrder},
	{"mixed", "Realistic mix: 30% order, 20% products, 15% customer, 10% search, 10% dashboard, 10% create_order, 5% sales", nil},
}

// The mix picks from the other scenarios, so it is wired up after allScenarios exists.
func init() {
	for i := range allScenarios {
		if allScenarios[i].Name == "mixed" {
			allScenarios[i].Next = mixedRequest
		}
	}
}

func mixedRequest(r *rand.Rand) Request {
	n := r.IntN(100)
	pick := func(name string) Request { return scenarioByName(name).Next(r) }
	switch {
	case n < 30:
		return pick("order")
	case n < 50:
		return pick("products")
	case n < 65:
		return pick("customer")
	case n < 75:
		return pick("search")
	case n < 85:
		return pick("dashboard")
	case n < 95:
		return pick("create_order")
	default:
		return pick("sales")
	}
}

func scenarioNames() []string {
	names := make([]string, len(allScenarios))
	for i, s := range allScenarios {
		names[i] = s.Name
	}
	return names
}

func scenarioByName(name string) Scenario {
	for _, s := range allScenarios {
		if s.Name == name {
			return s
		}
	}
	panic("unknown scenario " + name)
}

func pickScenarios(list string) ([]Scenario, error) {
	if list == "" || list == "all" {
		return allScenarios, nil
	}
	var out []Scenario
	for _, name := range strings.Split(list, ",") {
		name = strings.TrimSpace(name)
		if !slices.Contains(scenarioNames(), name) {
			return nil, fmt.Errorf("unknown scenario %q (known: %s)", name, strings.Join(scenarioNames(), ", "))
		}
		out = append(out, scenarioByName(name))
	}
	return out, nil
}

// checkRequests are the fixed requests whose answers must be identical across apps (props.app removed).
var checkRequests = []Request{
	page("/"),
	page("/products?page=1"),
	page("/products?page=1234"),
	page("/products?q=Ultra&page=2"),
	page("/products?q=nothing-matches"),
	page("/orders/1"),
	page("/orders/12345"),
	page("/orders/999999"),
	page("/reports/sales?days=7"),
	page("/reports/sales?days=90"),
	{Method: http.MethodGet, Path: "/api/customers/1", Expect: 200},
	{Method: http.MethodGet, Path: "/api/customers/123456", Expect: 200},
	{Method: http.MethodGet, Path: "/api/customers/9999999", Expect: 404},
	{Method: http.MethodGet, Path: "/orders/99999999", Inertia: true, Expect: 404},
	{Method: http.MethodPost, Path: "/api/orders", Body: []byte(`{"customer_id":1,"items":[]}`), Expect: 422},
}

func (r Request) bodyReader() *bytes.Reader { return bytes.NewReader(r.Body) }
