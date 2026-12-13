package reports

import (
	"time"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/bench"
)

type row struct {
	Day          string `json:"day"`
	Orders       int64  `json:"orders"`
	RevenueCents int64  `json:"revenue_cents"`
}

// Sales renders Reports/Sales: orders and revenue a day over the N days
// before the anchor date.
func Sales(r *web.Request) *web.Response {
	days := int(max(1, min(bench.QueryInt(r.URL.Query().Get("days"), 30), 365)))

	anchor, _ := time.Parse(time.DateTime, bench.Anchor)
	from := anchor.AddDate(0, 0, -days).Format(time.DateTime)

	rows, err := db.Select[row](r, `select date_format(created_at, '%Y-%m-%d') as day, count(*) as orders,
			cast(sum(total_cents) as signed) as revenue_cents
		from orders
		where created_at >= ? and created_at < ?
		group by day
		order by day`, from, bench.Anchor)
	if err != nil {
		return web.Fail(err)
	}
	if rows == nil {
		rows = []row{}
	}

	return inertia.Render("Reports/Sales", inertia.Props{"days": days, "rows": rows})
}
