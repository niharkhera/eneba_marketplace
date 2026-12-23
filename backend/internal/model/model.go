// Package model holds DTOs shared across modules (DRY).
package model

// ProductSummary is a catalog/search card. Money is a decimal string + currency.
type ProductSummary struct {
	ID            int      `json:"id"`
	Tag           string   `json:"tag"`
	Title         string   `json:"title"`
	Cover         string   `json:"cover"`
	Platform      string   `json:"platform"`
	Category      string   `json:"category"`
	LowestPrice   string   `json:"lowestPrice"`
	Currency      string   `json:"currency"`
	ListingsCount int      `json:"listingsCount"`
	MatchScore    *float64 `json:"matchScore,omitempty"` // search only
}
