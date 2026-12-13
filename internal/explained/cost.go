package explained

import "github.com/jackc/pgx/v5/pgtype"

// Dollars is what a version's AI cost, as Enhance with AI's box says it; nil when nothing is recorded.
func Dollars(n pgtype.Numeric) *float64 {
	f, err := n.Float64Value()
	if err != nil || !f.Valid {
		return nil
	}
	return &f.Float64
}
