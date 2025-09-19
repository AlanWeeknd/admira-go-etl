package etl

import (
	"testing"
	"time"
)

func TestTransformBasic(t *testing.T) {
	ads := AdsEnvelope{}
	ads.External.Ads.Performance = append(ads.External.Ads.Performance, struct {
		Date        string  `json:"date"`
		CampaignID  string  `json:"campaign_id"`
		Channel     string  `json:"channel"`
		Clicks      int     `json:"clicks"`
		Impressions int     `json:"impressions"`
		Cost        float64 `json:"cost"`
		UTMCampaign *string `json:"utm_campaign"`
		UTMSource   *string `json:"utm_source"`
		UTMMedium   *string `json:"utm_medium"`
	}{Date: "2025-08-01", CampaignID: "C-1", Channel: "google_ads", Clicks: 100, Impressions: 1000, Cost: 200.0, UTMCampaign: ptr("camp"), UTMSource: ptr("google"), UTMMedium: ptr("cpc")})

	crm := CRMEnvelope{}
	crm.External.CRM.Opportunities = append(crm.External.CRM.Opportunities, struct {
		OpportunityID string    `json:"opportunity_id"`
		ContactEmail  string    `json:"contact_email"`
		Stage         string    `json:"stage"`
		Amount        float64   `json:"amount"`
		CreatedAt     time.Time `json:"created_at"`
		UTMCampaign   *string   `json:"utm_campaign"`
		UTMSource     *string   `json:"utm_source"`
		UTMMedium     *string   `json:"utm_medium"`
	}{OpportunityID: "O-1", ContactEmail: "x@y", Stage: "closed_won", Amount: 500.0, CreatedAt: time.Date(2025,8,1,10,0,0,0,time.UTC), UTMCampaign: ptr("camp"), UTMSource: ptr("google"), UTMMedium: ptr("cpc")})

	aggs := Transform(ads, crm, nil)
	if len(aggs) != 1 { t.Fatalf("expected 1 got %d", len(aggs)) }
	m := aggs[0]
	if m.CPC != 2.0 { t.Fatalf("cpc expected 2.0 got %v", m.CPC) }
	if m.CPA != 200.0 { t.Fatalf("cpa expected 200 got %v", m.CPA) }
	if m.ROAS != 2.5 { t.Fatalf("roas expected 2.5 got %v", m.ROAS) }
}

func ptr(s string) *string { return &s }
