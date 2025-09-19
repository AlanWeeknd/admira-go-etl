package export

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"time"
)

type Exporter struct {
	Client *http.Client
	URL    string
	Secret string
}

func New(url, secret string) *Exporter {
	return &Exporter{
		Client: &http.Client{ Timeout: 10 * time.Second },
		URL: url,
		Secret: secret,
	}
}

func (e *Exporter) Post(body []byte) (int, error) {
	h := hmac.New(sha256.New, []byte(e.Secret))
	h.Write(body)
	sig := hex.EncodeToString(h.Sum(nil))

	req, _ := http.NewRequest(http.MethodPost, e.URL, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Signature", sig)
	resp, err := e.Client.Do(req)
	if err != nil { return 0, err }
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return resp.StatusCode, fmt.Errorf("export failed: %s", resp.Status)
	}
	return resp.StatusCode, nil
}
