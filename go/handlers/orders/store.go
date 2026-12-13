package orders

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/bench"
)

type message struct {
	Message string `json:"message"`
}

type created struct {
	ID         int64 `json:"id"`
	TotalCents int64 `json:"total_cents"`
}

type line struct {
	ProductID int64
	Quantity  int64
}

type newItem struct {
	OrderID        int64
	ProductID      int64
	Quantity       int64
	UnitPriceCents int64
}

type priced struct {
	ID         int64
	PriceCents int64
}

// invalid is input the database refutes (an unknown id), found inside the
// transaction, which rolls back.
type invalid string

func (e invalid) Error() string { return string(e) }

// Store places an order in one transaction: read the prices, insert the
// order and its items, and take the quantities off the stock.
func Store(r *web.Request) *web.Response {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return unprocessable(badShape)
	}
	customerID, lines, problem := parse(body)
	if problem != "" {
		return unprocessable(problem)
	}

	var result created
	err = db.TransactionWithAttempts(r, 3, func(ctx context.Context) error {
		placed, err := place(ctx, customerID, lines)
		result = placed

		return err
	})
	if msg, ok := errors.AsType[invalid](err); ok {
		return unprocessable(string(msg))
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.Created(result)
}

func place(ctx context.Context, customerID int64, lines []line) (created, error) {
	found, err := db.Select[int64](ctx, "select id from customers where id = ?", customerID)
	if err != nil {
		return created{}, err
	}
	if len(found) == 0 {
		return created{}, invalid(noCustomer)
	}

	ids := make([]int64, 0, len(lines))
	for _, l := range lines {
		ids = append(ids, l.ProductID)
	}
	products, err := db.Select[priced](ctx, "select id, price_cents from products where id in (?)", db.In(ids))
	if err != nil {
		return created{}, err
	}
	prices := make(map[int64]int64, len(products))
	for _, p := range products {
		prices[p.ID] = p.PriceCents
	}

	var total int64
	for _, l := range lines {
		price, ok := prices[l.ProductID]
		if !ok {
			return created{}, invalid(noProduct)
		}
		total += price * l.Quantity
	}

	res, err := db.Exec(ctx, "insert into orders (customer_id, status, total_cents, created_at) values (?, 'paid', ?, ?)",
		customerID, total, bench.Anchor)
	if err != nil {
		return created{}, err
	}
	orderID, err := res.LastInsertId()
	if err != nil {
		return created{}, err
	}

	items := make([]newItem, 0, len(lines))
	for _, l := range lines {
		items = append(items, newItem{OrderID: orderID, ProductID: l.ProductID, Quantity: l.Quantity, UnitPriceCents: prices[l.ProductID]})
	}
	if _, err := db.Exec(ctx, "insert into order_items (order_id, product_id, quantity, unit_price_cents) values ?",
		db.Rows(items, "order_id", "product_id", "quantity", "unit_price_cents")); err != nil {
		return created{}, err
	}

	for _, l := range lines {
		if _, err := db.Exec(ctx, "update products set stock = stock - ? where id = ?", l.Quantity, l.ProductID); err != nil {
			return created{}, err
		}
	}

	return created{ID: orderID, TotalCents: total}, nil
}

// The messages of invalid input, the same as the PHP reference app's.
const (
	badShape   = "customer_id and 1 to 10 items are required."
	badItem    = "Each item needs a product_id and a quantity of 1 to 20."
	noCustomer = "Unknown customer."
	noProduct  = "Unknown product."
)

// parse checks the body's shape: {"customer_id": int >= 1, "items": [{"product_id":
// int >= 1, "quantity": 1-20}, ...] with 1-10 items}.
func parse(body []byte) (int64, []line, string) {
	var in struct {
		CustomerID json.RawMessage `json:"customer_id"`
		Items      json.RawMessage `json:"items"`
	}
	if err := json.Unmarshal(body, &in); err != nil {
		return 0, nil, badShape
	}
	customerID, ok := integer(in.CustomerID)
	var raw []json.RawMessage
	if !ok || customerID < 1 || len(in.Items) == 0 || json.Unmarshal(in.Items, &raw) != nil || len(raw) < 1 || len(raw) > 10 {
		return 0, nil, badShape
	}

	lines := make([]line, 0, len(raw))
	for _, r := range raw {
		var it struct {
			ProductID json.RawMessage `json:"product_id"`
			Quantity  json.RawMessage `json:"quantity"`
		}
		if r = bytes.TrimSpace(r); len(r) == 0 || r[0] != '{' || json.Unmarshal(r, &it) != nil {
			return 0, nil, badItem
		}
		productID, ok1 := integer(it.ProductID)
		quantity, ok2 := integer(it.Quantity)
		if !ok1 || !ok2 || productID < 1 || quantity < 1 || quantity > 20 {
			return 0, nil, badItem
		}
		lines = append(lines, line{ProductID: productID, Quantity: quantity})
	}

	return customerID, lines, ""
}

// integer reads a JSON integer (not a string, a fraction, or null).
func integer(raw json.RawMessage) (int64, bool) {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 || (raw[0] != '-' && (raw[0] < '0' || raw[0] > '9')) {
		return 0, false
	}
	var n int64
	if err := json.Unmarshal(raw, &n); err != nil {
		return 0, false
	}

	return n, true
}

func unprocessable(msg string) *web.Response {
	return web.JSON(message{msg}).WithStatus(http.StatusUnprocessableEntity)
}
