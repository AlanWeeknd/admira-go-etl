package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/rs/zerolog"

	"github.com/alanweeknd/admira-go-etl/internal/etl"
	"github.com/alanweeknd/admira-go-etl/internal/export"
	"github.com/alanweeknd/admira-go-etl/internal/obs"
)

type Server struct {
	log    zerolog.Logger
	store  *etl.Store
	fetch  *etl.Fetcher
	start  time.Time
}

func NewServer() *Server {
	logger := obs.NewLogger()
	return &Server{
		log:   logger,
		store: etl.NewStore(),
		fetch: etl.NewFetcher(logger),
		start: time.Now(),
	}
}

func (s *Server) Routes() http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.Recoverer)
	r.Use(RequestID)
	r.Use(Logging(s.log))

	r.Get("/healthz", s.healthz)
	r.Get("/readyz", s.readyz)
	r.Handle("/_prom", promhttp.Handler())

	r.Post("/ingest/run", s.ingestRun)
	r.Get("/metrics/channel", s.metricsByChannel)
	r.Get("/metrics/funnel", s.metricsFunnel)
	r.Post("/export/run", s.exportRun)

	return r
}

func (s *Server) healthz(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(200)
	w.Write([]byte("ok"))
}
func (s *Server) readyz(w http.ResponseWriter, r *http.Request) {
	if !s.store.Ready() { http.Error(w, "not ready", 503); return }
	w.WriteHeader(200)
	w.Write([]byte("ready"))
}

func parseSince(q string) (*time.Time, error) {
	if strings.TrimSpace(q) == "" { return nil, nil }
	t, err := time.Parse("2006-01-02", q)
	if err != nil { return nil, fmt.Errorf("since debe ser YYYY-MM-DD: %w", err) }
	return &t, nil
}

func (s *Server) ingestRun(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	since, err := parseSince(r.URL.Query().Get("since"))
	if err != nil { http.Error(w, err.Error(), 400); return }

	adsURL := os.Getenv("ADS_API_URL")
	crmURL := os.Getenv("CRM_API_URL")
	if adsURL == "" || crmURL == "" { http.Error(w, "faltan ADS_API_URL/CRM_API_URL", 500); return }

	var ads etl.AdsEnvelope
	var crm etl.CRMEnvelope

	if err := s.fetchJSON(ctx, adsURL, &ads); err != nil {
		s.log.Error().Err(err).Msg("fetch ads failed")
		http.Error(w, "error fetching ads", 502); return
	}
	if err := s.fetchJSON(ctx, crmURL, &crm); err != nil {
		s.log.Error().Err(err).Msg("fetch crm failed")
		http.Error(w, "error fetching crm", 502); return
	}

	aggs := etl.Transform(ads, crm, since)
	for _, m := range aggs { s.store.UpsertMetric(m) }

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{"ingested": len(aggs)})
}

func (s *Server) fetchJSON(ctx context.Context, url string, target any) error {
	return s.fetch.FetchJSON(ctx, url, target)
}

// /metrics/channel?from&to&channel=...&limit&offset
func (s *Server) metricsByChannel(w http.ResponseWriter, r *http.Request) {
	from, to, err := parseRange(r.URL.Query().Get("from"), r.URL.Query().Get("to"))
	if err != nil { http.Error(w, err.Error(), 400); return }
	channel := strings.ToLower(r.URL.Query().Get("channel"))
	campaignID := r.URL.Query().Get("campaign_id")
	utmC := strings.ToLower(r.URL.Query().Get("utm_campaign"))
	utmS := strings.ToLower(r.URL.Query().Get("utm_source"))
	utmM := strings.ToLower(r.URL.Query().Get("utm_medium"))
	limit, offset := parsePage(r.URL.Query().Get("limit"), r.URL.Query().Get("offset"))

	all := s.store.ListMetrics()
	filtered := make([]map[string]any, 0, len(all))
	for _, m := range all {
		if !inRange(m.Date, from, to) { continue }
		if channel != "" && strings.ToLower(m.Channel) != channel { continue }
		if campaignID != "" && m.CampaignID != campaignID { continue }
		if utmC != "" && strings.ToLower(m.UTMCampaign) != utmC { continue }
		if utmS != "" && strings.ToLower(m.UTMSource) != utmS { continue }
		if utmM != "" && strings.ToLower(m.UTMMedium) != utmM { continue }

		filtered = append(filtered, map[string]any{
			"date": m.Date, "channel": m.Channel, "campaign_id": m.CampaignID,
			"utm_campaign": m.UTMCampaign, "utm_source": m.UTMSource, "utm_medium": m.UTMMedium,
			"clicks": m.Clicks, "impressions": m.Impressions, "cost": m.Cost,
			"leads": m.Leads, "opportunities": m.Opportunities, "closed_won": m.ClosedWon, "revenue": m.Revenue,
			"cpc": m.CPC, "cpa": m.CPA, "cvr_lead_to_opp": m.CVRLeadToOpp, "cvr_opp_to_won": m.CVROppToWon, "roas": m.ROAS,
		})
	}

	sort.Slice(filtered, func(i,j int) bool {
		a, b := filtered[i], filtered[j]
		if a["date"].(string) != b["date"].(string) { return a["date"].(string) < b["date"].(string) }
		if a["channel"].(string) != b["channel"].(string) { return a["channel"].(string) < b["channel"].(string) }
		return a["campaign_id"].(string) < b["campaign_id"].(string)
	})

	end := offset+limit
	if limit == 0 { end = len(filtered) }
	if end > len(filtered) { end = len(filtered) }
	if offset > len(filtered) { offset = len(filtered) }
	paged := filtered[offset:end]

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{"count": len(filtered), "items": paged})
}

// /metrics/funnel?from&to&utm_campaign=...&limit&offset
func (s *Server) metricsFunnel(w http.ResponseWriter, r *http.Request) {
	from, to, err := parseRange(r.URL.Query().Get("from"), r.URL.Query().Get("to"))
	if err != nil { http.Error(w, err.Error(), 400); return }
	utmC := strings.ToLower(r.URL.Query().Get("utm_campaign"))
	limit, offset := parsePage(r.URL.Query().Get("limit"), r.URL.Query().Get("offset"))

	all := s.store.ListMetrics()
	filtered := make([]map[string]any, 0, len(all))
	for _, m := range all {
		if !inRange(m.Date, from, to) { continue }
		if utmC != "" && strings.ToLower(m.UTMCampaign) != utmC { continue }
		filtered = append(filtered, map[string]any{
			"date": m.Date, "utm_campaign": m.UTMCampaign, "utm_source": m.UTMSource, "utm_medium": m.UTMMedium,
			"clicks": m.Clicks, "leads": m.Leads, "opportunities": m.Opportunities, "closed_won": m.ClosedWon,
			"cvr_lead_to_opp": m.CVRLeadToOpp, "cvr_opp_to_won": m.CVROppToWon,
		})
	}

	sort.Slice(filtered, func(i,j int) bool { return filtered[i]["date"].(string) < filtered[j]["date"].(string) })

	end := offset+limit
	if limit == 0 { end = len(filtered) }
	if end > len(filtered) { end = len(filtered) }
	if offset > len(filtered) { offset = len(filtered) }
	paged := filtered[offset:end]

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{"count": len(filtered), "items": paged})
}

func parseRange(fromS, toS string) (time.Time, time.Time, error) {
	from := time.Date(1970,1,1,0,0,0,0,time.UTC)
	to := time.Date(3000,1,1,0,0,0,0,time.UTC)
	var err error
	if strings.TrimSpace(fromS) != "" {
		from, err = time.Parse("2006-01-02", fromS)
		if err != nil { return from, to, fmt.Errorf("from debe ser YYYY-MM-DD") }
	}
	if strings.TrimSpace(toS) != "" {
		to, err = time.Parse("2006-01-02", toS)
		if err != nil { return from, to, fmt.Errorf("to debe ser YYYY-MM-DD") }
	}
	return from, to, nil
}

func parsePage(limitS, offsetS string) (limit, offset int) {
	limit = 50
	offset = 0
	if l, err := strconv.Atoi(strings.TrimSpace(limitS)); err == nil && l >= 0 { limit = l }
	if o, err := strconv.Atoi(strings.TrimSpace(offsetS)); err == nil && o >= 0 { offset = o }
	return
}

func inRange(dateStr string, from, to time.Time) bool {
	t, err := time.Parse("2006-01-02", dateStr)
	if err != nil { return false }
	if t.Before(from) { return false }
	if t.After(to) { return false }
	return true
}

func (s *Server) exportRun(w http.ResponseWriter, r *http.Request) {
	date := r.URL.Query().Get("date")
	if strings.TrimSpace(date) == "" { http.Error(w, "date requerido YYYY-MM-DD", 400); return }
	// Consolidar por día
	var items []map[string]any
	for _, m := range s.store.ListMetrics() {
		if m.Date != date { continue }
		items = append(items, map[string]any{
			"date": m.Date, "channel": m.Channel, "campaign_id": m.CampaignID,
			"clicks": m.Clicks, "impressions": m.Impressions, "cost": m.Cost,
			"leads": m.Leads, "opportunities": m.Opportunities, "closed_won": m.ClosedWon, "revenue": m.Revenue,
			"cpc": m.CPC, "cpa": m.CPA, "cvr_lead_to_opp": m.CVRLeadToOpp, "cvr_opp_to_won": m.CVROppToWon, "roas": m.ROAS,
		})
	}
	if len(items) == 0 { http.Error(w, "no hay datos para esa fecha", 404); return }

	body, _ := json.Marshal(items)
	url := os.Getenv("SINK_URL")
	secret := os.Getenv("SINK_SECRET")
	if url == "" || secret == "" { http.Error(w, "faltan SINK_URL/SINK_SECRET", 500); return }

	exp := export.New(url, secret)
	code, err := exp.Post(body)
	if err != nil {
		s.log.Error().Err(err).Int("status", code).Msg("export failed")
		http.Error(w, fmt.Sprintf("export error: %v", err), 502)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(200)
	w.Write(body)
}
