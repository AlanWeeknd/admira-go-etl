package etl

import (
	"strings"
	"time"
	"sort"
	"github.com/alanweeknd/admira-go-etl/internal/models"
)

func strPtrOrEmpty(p *string) string {
	if p == nil { return "" }
	return *p
}

func normUTMs(camp, src, med *string) (string, string, string) {
	return strings.ToLower(strings.TrimSpace(strPtrOrEmpty(camp))), strings.ToLower(strings.TrimSpace(strPtrOrEmpty(src))), strings.ToLower(strings.TrimSpace(strPtrOrEmpty(med)))
}

func parseDateOr(dateStr string, fallback time.Time) time.Time {
	// Try YYYY-MM-DD first
	if t, err := time.Parse("2006-01-02", dateStr); err == nil { return t }
	// Last resort: RFC3339
	if t, err := time.Parse(time.RFC3339, dateStr); err == nil { return t }
	return fallback
}

type rollup struct {
	clicks, impressions int
	cost, revenue       float64
	leads, opps, won    int
	date, channel, campaignID string
	utmCampaign, utmSource, utmMedium string
}

func classifyStage(stage string) (isLead, isOpp, isWon bool) {
	s := strings.ToLower(strings.TrimSpace(stage))
	switch s {
	case "closed_won", "won" : return true, true, true
	case "opportunity", "qualified", "proposal": return true, true, false
	case "lead", "mql", "new", "contacted", "prospect": return true, false, false
	default:	// unknown -> count as lead only
		return true, false, false
	}
}

// Transform cruza ADS y CRM por UTM con fallbacks y calcula métricas.
func Transform(ads AdsEnvelope, crm CRMEnvelope, since *time.Time) []models.AggregatedMetrics {
	roll := map[Key]*rollup{}
	min := time.Date(1970,1,1,0,0,0,0,time.UTC)
	if since != nil { min = *since }

	// 1) Ads: agrupar por fecha+canal+campaignID+UTM tripleta (con fallback)
	for _, p := range ads.External.Ads.Performance {
		date := parseDateOr(p.Date, min)
		if date.Before(min) { continue }
		utmC, utmS, utmM := normUTMs(p.UTMCampaign, p.UTMSource, p.UTMMedium)
		key := Key{Date: date.Format("2006-01-02"), Channel: strings.ToLower(p.Channel), CampaignID: p.CampaignID, UTMCampaign: utmC, UTMSource: utmS, UTMMedium: utmM}
		// fallback: si están vacíos, usar "unknown" para mantener unión relajada
		if key.UTMCampaign == "" { key.UTMCampaign = "unknown" }
		if key.UTMSource == "" { key.UTMSource = "unknown" }
		if key.UTMMedium == "" { key.UTMMedium = "unknown" }

		r := roll[key]
		if r == nil {
			r = &rollup{date: key.Date, channel: key.Channel, campaignID: key.CampaignID, utmCampaign: key.UTMCampaign, utmSource: key.UTMSource, utmMedium: key.UTMMedium}
			roll[key] = r
		}
		r.clicks += p.Clicks
		r.impressions += p.Impressions
		r.cost += p.Cost
	}

	// 2) CRM: sumar por fecha (use created_at date), uniendo por UTM fallbacks
	for _, o := range crm.External.CRM.Opportunities {
		date := o.CreatedAt
		if date.IsZero() { date = min }
		if date.Before(min) { continue }
		utmC, utmS, utmM := normUTMs(o.UTMCampaign, o.UTMSource, o.UTMMedium)

		// Intentar keys desde más específicos a menos
		candidates := []Key{
			{Date: date.Format("2006-01-02"), Channel: "", CampaignID: "", UTMCampaign: utmC, UTMSource: utmS, UTMMedium: utmM},
			{Date: date.Format("2006-01-02"), Channel: "", CampaignID: "", UTMCampaign: utmC, UTMSource: utmS, UTMMedium: ""},
			{Date: date.Format("2006-01-02"), Channel: "", CampaignID: "", UTMCampaign: utmC, UTMSource: "", UTMMedium: ""},
			{Date: date.Format("2006-01-02"), Channel: "", CampaignID: "", UTMCampaign: "unknown", UTMSource: "unknown", UTMMedium: "unknown"},
		}

		matched := false
		for _, cand := range candidates {
			// buscar cualquier rollup con esa combinación de UTM y misma fecha (ignorando channel/campaignID)
			for k := range roll {
				if k.Date == cand.Date && k.UTMCampaign == (cand.UTMCampaign) && k.UTMSource == (cand.UTMSource) && k.UTMMedium == (cand.UTMMedium) {
					r := roll[k]
					lead, opp, won := classifyStage(o.Stage)
					if lead { r.leads++ }
					if opp { r.opps++ }
					if won { r.won++; r.revenue += o.Amount }
					matched = true
				}
			}
		}
		if !matched {
			// no hubo ads para ese utm, crear bucket con channel/campaign vacíos y utms calculados
			key := Key{Date: date.Format("2006-01-02"), Channel: "unknown", CampaignID: "unknown", UTMCampaign: utmC, UTMSource: utmS, UTMMedium: utmM}
			if key.UTMCampaign == "" { key.UTMCampaign = "unknown" }
			if key.UTMSource == "" { key.UTMSource = "unknown" }
			if key.UTMMedium == "" { key.UTMMedium = "unknown" }
			r := roll[key]
			if r == nil {
				r = &rollup{date: key.Date, channel: key.Channel, campaignID: key.CampaignID, utmCampaign: key.UTMCampaign, utmSource: key.UTMSource, utmMedium: key.UTMMedium}
				roll[key] = r
			}
			lead, opp, won := classifyStage(o.Stage)
			if lead { r.leads++ }
			if opp { r.opps++ }
			if won { r.won++; r.revenue += o.Amount }
		}
	}

	// 3) Calcular métricas derivadas
	res := make([]models.AggregatedMetrics, 0, len(roll))
	for _, r := range roll {
		cpc := 0.0
		if r.clicks > 0 { cpc = r.cost / float64(r.clicks) }
		cpa := 0.0
		if r.leads > 0 { cpa = r.cost / float64(r.leads) }
		cvr1 := 0.0
		if r.leads > 0 { cvr1 = float64(r.opps) / float64(r.leads) }
		cvr2 := 0.0
		if r.opps > 0 { cvr2 = float64(r.won) / float64(r.opps) }
		roas := 0.0
		if r.cost > 0 { roas = r.revenue / r.cost }

		res = append(res, models.AggregatedMetrics{
			Date: r.date, Channel: r.channel, CampaignID: r.campaignID,
			UTMCampaign: r.utmCampaign, UTMSource: r.utmSource, UTMMedium: r.utmMedium,
			Clicks: r.clicks, Impressions: r.impressions, Cost: r.cost,
			Leads: r.leads, Opportunities: r.opps, ClosedWon: r.won, Revenue: r.revenue,
			CPC: cpc, CPA: cpa, CVRLeadToOpp: cvr1, CVROppToWon: cvr2, ROAS: roas,
		})
	}

	// Orden estable por fecha+channel+campaign
	sort.Slice(res, func(i, j int) bool {
		if res[i].Date != res[j].Date { return res[i].Date < res[j].Date }
		if res[i].Channel != res[j].Channel { return res[i].Channel < res[j].Channel }
		if res[i].CampaignID != res[j].CampaignID { return res[i].CampaignID < res[j].CampaignID }
		return res[i].UTMCampaign < res[j].UTMCampaign
	})
	return res
}
