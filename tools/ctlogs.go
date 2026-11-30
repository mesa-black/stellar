//go:build ignore

// Command ctlogs writes ctlogs.json, and its copy in extension/: the certificate logs Stellar knows,
// with the public key of each, taken from the list Chrome publishes. A log
// serves a few months of certificates and then another takes over, so the
// file has to be refreshed a few times a year: run "make ctlogs".
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"sort"
)

const source = "https://www.gstatic.com/ct/log_list/v3/log_list.json"

type log struct {
	Description string                     `json:"description"`
	ID          string                     `json:"log_id"`
	Key         string                     `json:"key"`
	State       map[string]json.RawMessage `json:"state"`
}

func main() {
	resp, err := http.Get(source)
	if err != nil {
		fail(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		fail(fmt.Errorf("%s answered %d", source, resp.StatusCode))
	}
	var list struct {
		Timestamp string `json:"log_list_timestamp"`
		Operators []struct {
			Name  string `json:"name"`
			Logs  []log  `json:"logs"`
			Tiled []log  `json:"tiled_logs"`
		} `json:"operators"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&list); err != nil {
		fail(err)
	}
	type entry struct {
		ID       string `json:"id"`
		Key      string `json:"key"`
		Name     string `json:"name"`
		Operator string `json:"operator"`
	}
	out := struct {
		Source string  `json:"source"`
		As     string  `json:"as_of"`
		Logs   []entry `json:"logs"`
	}{Source: source, As: list.Timestamp}
	for _, op := range list.Operators {
		for _, l := range append(op.Logs, op.Tiled...) {
			// A rejected log was never trusted, and a pending one is not
			// yet. A retired one stays: its old receipts are still in
			// certificates.
			if _, rejected := l.State["rejected"]; rejected {
				continue
			}
			if _, pending := l.State["pending"]; pending {
				continue
			}
			out.Logs = append(out.Logs, entry{l.ID, l.Key, l.Description, op.Name})
		}
	}
	if len(out.Logs) < 20 {
		fail(fmt.Errorf("only %d logs in the list: refusing to write it", len(out.Logs)))
	}
	sort.Slice(out.Logs, func(a, b int) bool { return out.Logs[a].Name < out.Logs[b].Name })
	data, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		fail(err)
	}
	// The program builds the first in; the Firefox extension ships the
	// second, and a test holds them equal.
	for _, name := range []string{"ctlogs.json", "extension/ctlogs.json"} {
		if err := os.WriteFile(name, append(data, '\n'), 0o644); err != nil {
			fail(err)
		}
	}
	fmt.Printf("ctlogs.json: %d logs as of %s\n", len(out.Logs), out.As)
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "ctlogs:", err)
	os.Exit(1)
}
