package etl

import (
	"time"
)

type AdsEnvelope struct {
	External struct {
		Ads struct {
			Performance []struct {
				Date        string   `json:"date"`
				CampaignID  string   `json:"campaign_id"`
				Channel     string   `json:"channel"`
				Clicks      int      `json:"clicks"`
				Impressions int      `json:"impressions"`
				Cost        float64  `json:"cost"`
				UTMCampaign *string  `json:"utm_campaign"`
				UTMSource   *string  `json:"utm_source"`
				UTMMedium   *string  `json:"utm_medium"`
			} `json:"performance"`
		} `json:"ads"`
	} `json:"external"`
}

type CRMEnvelope struct {
	External struct {
		CRM struct {
			Opportunities []struct {
				OpportunityID string    `json:"opportunity_id"`
				ContactEmail  string    `json:"contact_email"`
				Stage         string    `json:"stage"`
				Amount        float64   `json:"amount"`
				CreatedAt     time.Time `json:"created_at"`
				UTMCampaign   *string   `json:"utm_campaign"`
				UTMSource     *string   `json:"utm_source"`
				UTMMedium     *string   `json:"utm_medium"`
			} `json:"opportunities"`
		} `json:"crm"`
	} `json:"external"`
}

type Key struct {
	Date        string
	Channel     string
	CampaignID  string
	UTMCampaign string
	UTMSource   string
	UTMMedium   string
}
