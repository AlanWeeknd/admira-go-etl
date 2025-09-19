package etl

import (
	"sync"
	"github.com/alanweeknd/admira-go-etl/internal/models"
)

type Store struct {
	mu           sync.RWMutex
	metrics      []models.AggregatedMetrics
	seenAds      map[string]struct{}
	seenCRM      map[string]struct{}
	ready        bool
}

func NewStore() *Store {
	return &Store{
		metrics: make([]models.AggregatedMetrics, 0, 1024),
		seenAds: map[string]struct{}{},
		seenCRM: map[string]struct{}{},
		ready: true,
	}
}

func (s *Store) Ready() bool {
	s.mu.RLock(); defer s.mu.RUnlock()
	return s.ready
}

func (s *Store) MarkReady(r bool) {
	s.mu.Lock(); defer s.mu.Unlock()
	s.ready = r
}

func (s *Store) UpsertMetric(m models.AggregatedMetrics) {
	s.mu.Lock(); defer s.mu.Unlock()
	// Replace if same key (date+channel+campaign_id+utm triplet)
	for i := range s.metrics {
		if s.metrics[i].Date == m.Date &&
			s.metrics[i].Channel == m.Channel &&
			s.metrics[i].CampaignID == m.CampaignID &&
			s.metrics[i].UTMCampaign == m.UTMCampaign &&
			s.metrics[i].UTMSource == m.UTMSource &&
			s.metrics[i].UTMMedium == m.UTMMedium {
			s.metrics[i] = m
			return
		}
	}
	s.metrics = append(s.metrics, m)
}

func (s *Store) ListMetrics() []models.AggregatedMetrics {
	s.mu.RLock(); defer s.mu.RUnlock()
	res := make([]models.AggregatedMetrics, len(s.metrics))
	copy(res, s.metrics)
	return res
}

func (s *Store) SeenAds(key string) bool {
	s.mu.RLock(); _, ok := s.seenAds[key]; s.mu.RUnlock(); return ok
}
func (s *Store) MarkSeenAds(key string) {
	s.mu.Lock(); s.seenAds[key] = struct{}{}; s.mu.Unlock()
}
func (s *Store) SeenCRM(key string) bool {
	s.mu.RLock(); _, ok := s.seenCRM[key]; s.mu.RUnlock(); return ok
}
func (s *Store) MarkSeenCRM(key string) {
	s.mu.Lock(); s.seenCRM[key] = struct{}{}; s.mu.Unlock()
}
