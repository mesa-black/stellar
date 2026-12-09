package web

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"math"
	"net"
	"net/http"
	"net/url"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/mesa-black/stellar"
)

// Every certificate a public authority issues is written in public logs
// (Certificate Transparency). Read by key, those logs answer a question the
// site itself cannot: which keys hold, today, a valid certificate for this
// name? More than one is ordinary around a renewal. One nobody recognises is
// a certificate somebody obtained for the name.
//
// The logs are read through Cert Spotter (SSLMate), whose answer already
// carries the SHA-256 of each certificate's key: the digest a sky is drawn
// from. Two things follow from using somebody else's service, and the page
// says both. The name the visitor typed is sent to it, so nothing is asked
// until the visitor asks. And it answers with the certificates that have not
// expired, so this is the present, not a history.

// Issuance is one certificate found in the logs, reduced to what a sky needs.
type Issuance struct {
	Key       [32]byte
	NotBefore time.Time
	NotAfter  time.Time
	Issuer    string
	// KeyAlgorithm names the key, e.g. "ECDSA P-256", when the log service
	// gave the certificate itself; PostQuantum says whether a quantum
	// computer could not forge its signatures.
	KeyAlgorithm string
	PostQuantum  bool
}

// Logs returns the unexpired certificates the public logs hold for a host.
type Logs func(ctx context.Context, host string) ([]Issuance, error)

const (
	logsTTL = 4 * time.Hour
	logsMax = 12
)

var errLogsBusy = errors.New("the log service refuses more questions for now")

// CertSpotter asks SSLMate's Cert Spotter. The address is fixed; only the
// host name, already validated, goes into the query.
func CertSpotter(ctx context.Context, host string) ([]Issuance, error) {
	query := url.Values{"domain": {host}, "match_wildcards": {"true"}, "expand": {"issuer", "cert_der"}}
	req, err := http.NewRequestWithContext(ctx, "GET", "https://api.certspotter.com/v1/issuances?"+query.Encode(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "stellar (+https://github.com/mesa-black/stellar)")
	resp, err := logsClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	switch {
	case resp.StatusCode == http.StatusTooManyRequests:
		return nil, errLogsBusy
	case resp.StatusCode != http.StatusOK:
		return nil, fmt.Errorf("log service answered %d", resp.StatusCode)
	}
	var raw []struct {
		Pubkey    string    `json:"pubkey_sha256"`
		NotBefore time.Time `json:"not_before"`
		NotAfter  time.Time `json:"not_after"`
		Issuer    struct {
			Friendly string `json:"friendly_name"`
			Name     string `json:"name"`
		} `json:"issuer"`
		Cert []byte `json:"cert_der"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(nil, resp.Body, 4<<20)).Decode(&raw); err != nil {
		return nil, err
	}
	out := make([]Issuance, 0, len(raw))
	for _, r := range raw {
		key, err := hex.DecodeString(r.Pubkey)
		if err != nil || len(key) != 32 {
			continue
		}
		issuer := r.Issuer.Friendly
		if issuer == "" {
			issuer = r.Issuer.Name
		}
		is := Issuance{Key: [32]byte(key), NotBefore: r.NotBefore, NotAfter: r.NotAfter, Issuer: issuer}
		is.KeyAlgorithm, is.PostQuantum = stellar.CertificateKey(r.Cert)
		out = append(out, is)
	}
	return out, nil
}

// logsClient reaches public addresses only, like every connection this
// server opens, and follows no redirection.
var logsClient = &http.Client{
	Timeout: 8 * time.Second,
	Transport: &http.Transport{
		DialContext:         (&net.Dialer{Timeout: 4 * time.Second, Control: publicOnly}).DialContext,
		TLSHandshakeTimeout: 4 * time.Second,
		MaxIdleConns:        2,
	},
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

type cachedLogs struct {
	issuances []Issuance
	at        time.Time
}

// loggedSky is one key found in the logs, as the page shows it.
type loggedSky struct {
	Name        string
	Fingerprint string
	SVG         template.HTML
	Since       string
	Until       string
	Issuer      string
	Key         string
	PostQuantum bool
	Count       int
	Current     bool
}

// logged asks the logs for a host, through a cache: the service allows a
// hundred questions an hour, and its answers change a few times a quarter.
func (s *Server) logged(ctx context.Context, host string) ([]Issuance, error) {
	s.mu.Lock()
	hit, ok := s.logs[host]
	s.mu.Unlock()
	if ok && s.now().Sub(hit.at) < logsTTL {
		return hit.issuances, nil
	}
	ctx, cancel := context.WithTimeout(ctx, lookupBudget)
	defer cancel()
	issuances, err := s.Logs(ctx, host)
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	if len(s.logs) >= cacheMax {
		clear(s.logs)
	}
	s.logs[host] = cachedLogs{issuances, s.now()}
	s.mu.Unlock()
	return issuances, nil
}

// showLogs puts on the page the keys that hold a valid certificate for the
// host, most recent first, and says whether the key the site showed is one
// of them.
func (v *view) showLogs(issuances []Issuance, seen [32]byte, now time.Time) {
	type span struct {
		since, until time.Time
		issuer       string
		key          string
		quantum      bool
		count        int
	}
	byKey := map[[32]byte]*span{}
	var order [][32]byte
	for _, is := range issuances {
		sp, ok := byKey[is.Key]
		if !ok {
			sp = &span{since: is.NotBefore, until: is.NotAfter, issuer: is.Issuer}
			byKey[is.Key] = sp
			order = append(order, is.Key)
		}
		if sp.key == "" {
			sp.key, sp.quantum = is.KeyAlgorithm, is.PostQuantum
		}
		if is.NotBefore.Before(sp.since) {
			sp.since = is.NotBefore
		}
		if is.NotAfter.After(sp.until) {
			sp.until = is.NotAfter
		}
		sp.count++
	}
	sort.SliceStable(order, func(a, b int) bool { return byKey[order[a]].since.After(byKey[order[b]].since) })
	if len(order) > logsMax {
		order = order[:logsMax]
	}

	v.LogsState = "empty"
	var bars []friezeBar
	for _, key := range order {
		sp := byKey[key]
		c := stellar.New(key)
		sky := loggedSky{
			Name:        c.Name,
			Fingerprint: stellar.Key{Digest: key}.Fingerprint(),
			SVG:         template.HTML(c.SVG(200, "")),
			Since:       longDate(v.Lang, sp.since),
			Until:       longDate(v.Lang, sp.until),
			Issuer:      sp.issuer,
			Key:         sp.key,
			PostQuantum: sp.quantum,
			Count:       sp.count,
			Current:     key == seen,
		}
		if sky.Current {
			v.LogsCurrent = true
		}
		if sky.Key != "" {
			v.LogsKeyed++
		}
		if sky.PostQuantum {
			v.LogsQuantum++
		}
		v.Logs = append(v.Logs, sky)
		v.LogsState = "shown"
		bars = append(bars, friezeBar{sky.Name, sp.since, sp.until, sky.Current})
	}
	v.LogsFrieze = frieze(bars, now, v.S("logs.today"), func(t time.Time) string { return longDate(v.Lang, t) })
}

// friezeBar is one certificate on the frieze: whose key, and from when to
// when it is valid.
type friezeBar struct {
	name         string
	since, until time.Time
	current      bool
}

// frieze draws the certificates of a host along time: one line each, from
// the day it was issued to the day it expires, and a mark for today. It
// shows what a list of dates does not: that the certificates overlap, and
// that the one a site serves is seldom the last one it obtained. A bar is
// marked "current" for the key the site showed, "later" for a certificate
// issued after that one, and is plain otherwise.
func frieze(bars []friezeBar, now time.Time, today string, date func(time.Time) string) template.HTML {
	if len(bars) < 2 {
		return ""
	}
	first, last := bars[0].since, bars[0].until
	var shown *friezeBar
	for i := range bars {
		if bars[i].since.Before(first) {
			first = bars[i].since
		}
		if bars[i].until.After(last) {
			last = bars[i].until
		}
		if bars[i].current {
			shown = &bars[i]
		}
	}
	whole := last.Sub(first).Seconds()
	if whole <= 0 {
		return ""
	}
	const (
		// As wide as the page's column (920px), so that its text is drawn
		// at its own size and the bars run to the end of the section's rule.
		width, names, row, top = 920.0, 150.0, 18.0, 22.0
	)
	x := func(t time.Time) float64 {
		share := t.Sub(first).Seconds() / whole
		return names + math.Max(0, math.Min(1, share))*(width-names)
	}
	height := top + row*float64(len(bars)) + 22
	var b strings.Builder
	fmt.Fprintf(&b, `<svg class="frieze" viewBox="0 0 %g %g" role="img" aria-label="%s">`, width, height, template.HTMLEscapeString(today+": "+date(now)))
	for i, bar := range bars {
		class := "bar"
		switch {
		case bar.current:
			class += " current"
		case shown != nil && bar.since.After(shown.since):
			class += " later"
		}
		y := top + row*float64(i)
		from, to := x(bar.since), x(bar.until)
		fmt.Fprintf(&b, `<g class="%s"><text x="0" y="%.1f">%s</text><rect x="%.1f" y="%.1f" width="%.1f" height="6" rx="3"/></g>`,
			class, y+9, template.HTMLEscapeString(bar.name), from, y+3, math.Max(2, to-from))
	}
	if !now.Before(first) && !now.After(last) {
		at := x(now)
		anchor := "middle"
		if at > width-60 {
			anchor = "end"
		}
		fmt.Fprintf(&b, `<g class="today"><line x1="%.1f" y1="%g" x2="%.1f" y2="%.1f"/><text x="%.1f" y="11" text-anchor="%s">%s</text></g>`,
			at, top-6, at, top+row*float64(len(bars)), at, anchor, template.HTMLEscapeString(today))
	}
	fmt.Fprintf(&b, `<g class="ends"><text x="%g" y="%.1f">%s</text><text x="%g" y="%.1f" text-anchor="end">%s</text></g></svg>`,
		names, height-4, template.HTMLEscapeString(date(first)), width, height-4, template.HTMLEscapeString(date(last)))
	return template.HTML(b.String())
}

// receiptLine is one receipt as the page lists it: the log, the day it
// took the certificate in, and what the check gave ("ok", "bad",
// "unknown").
type receiptLine struct {
	Log, At, State string
}

// logged sums up the receipts a host's certificate carries: how many
// verify, from whose logs, and since when the certificate is public. Each
// receipt is listed too: what was checked is said, not only concluded.
func (v *view) logged(seen stellar.Host) {
	if seen.Version == "" {
		return
	}
	var verified, failed, unknown int
	var operators []string
	var since time.Time
	for _, r := range seen.Receipts {
		line := receiptLine{Log: r.Log, At: longDate(v.Lang, r.At)}
		switch {
		case !r.Known:
			unknown++
			line.Log, line.State = v.S("logged.log.unknown"), "unknown"
		case !r.Verified:
			failed++
			line.State = "bad"
			if seen.ReceiptsBlind {
				line.State = "unknown"
			}
		default:
			verified++
			line.State = "ok"
			if !slices.Contains(operators, r.Operator) {
				operators = append(operators, r.Operator)
			}
			if since.IsZero() || r.At.Before(since) {
				since = r.At
			}
		}
		v.Receipts = append(v.Receipts, line)
	}
	switch {
	case len(seen.Receipts) == 0:
		v.Logged, v.LoggedText = "none", v.T("logged.none")
	case seen.ReceiptsBlind && failed > 0:
		v.Logged, v.LoggedText = "blind", v.T("logged.blind")
	case failed > 0:
		v.Logged, v.LoggedText = "bad", v.T("logged.bad", failed, len(seen.Receipts))
	case verified == 0:
		v.Logged, v.LoggedText = "unknown", v.T("logged.unknown", unknown)
	default:
		v.Logged, v.LoggedText = "ok", v.T("logged.ok", verified, strings.Join(operators, ", "), longDate(v.Lang, since))
	}
}
