// Copyright 2024 The Prometheus Authors
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package main

import "testing"

var percentileLog = []byte(`2017-08-30T08:10:04.786350+00:00 some-node.example.org rsyslogd-pstats: { "name": "global", "origin": "percentile", "values": { } }`)

func TestPercentileStatLineIsHandled(t *testing.T) {
	if got, want := getStatType(percentileLog), rsyslogPercentile; got != want {
		t.Errorf("detected pstat type should be %d but is %d", want, got)
	}

	exporter := newRsyslogExporter()
	if err := exporter.handleStatLine(percentileLog); err != nil {
		t.Fatalf("expected a percentile stats line to be handled, got: %v", err)
	}
}

func TestPercentileToPoints(t *testing.T) {
	log := []byte(`{ "name": "global", "origin": "percentile", "values": { "omfile.write": 42 } }`)

	pstat, err := newPercentileFromJSON(log)
	if err != nil {
		t.Fatalf("expected parsing percentile stat not to fail, got: %v", err)
	}

	points := pstat.toPoints()
	if len(points) != 1 {
		t.Fatalf("expected one point, got %d", len(points))
	}
	if want, got := "percentile_global", points[0].Name; want != got {
		t.Errorf("want '%s', got '%s'", want, got)
	}
	if want, got := int64(42), points[0].Value; want != got {
		t.Errorf("want '%d', got '%d'", want, got)
	}
	if want, got := "omfile.write", points[0].LabelValue; want != got {
		t.Errorf("want '%s', got '%s'", want, got)
	}
}

func TestPercentileFilledRecordIsNotAnAction(t *testing.T) {
	actionLog := []byte(`2017-08-30T08:10:04.786350+00:00 some-node.example.org rsyslogd-pstats: { "name": "global", "origin": "core.action", "processed": 37, "failed": 1, "suspended": 0, "suspended.duration": 0, "resumed": 0 }`)
	percentileFilledLog := []byte(`2017-08-30T08:10:04.786350+00:00 some-node.example.org rsyslogd-pstats: { "name": "global", "origin": "percentile", "values": { "processed_latency": 12, "latency": 7 } }`)
	percentileBucketLog := []byte(`2017-08-30T08:10:04.786350+00:00 some-node.example.org rsyslogd-pstats: { "name": "host_statistics", "origin": "percentile.bucket", "values": { "processed_latency|p95": 1950, "latency|p50": 1500 } }`)

	for _, line := range [][]byte{percentileFilledLog, percentileBucketLog} {
		if got, want := getStatType(line), rsyslogPercentile; got != want {
			t.Errorf("detected pstat type should be %d but is %d for %s", want, got, line)
		}
	}

	exporter := newRsyslogExporter()
	for _, line := range [][]byte{actionLog, percentileFilledLog, percentileBucketLog} {
		if err := exporter.handleStatLine(line); err != nil {
			t.Fatalf("expected stats line to be handled, got: %v", err)
		}
	}

	wantValues := map[string]float64{
		"action_processed.global":                          37,
		"percentile_global.processed_latency":              12,
		"percentile_global.latency":                        7,
		"percentile_host_statistics.processed_latency|p95": 1950,
		"percentile_host_statistics.latency|p50":           1500,
	}
	for key, want := range wantValues {
		p, err := exporter.get(key)
		if err != nil {
			t.Errorf("expected point %q to exist: %v (have %v)", key, err, exporter.keys())
			continue
		}
		if got := p.promValue(); got != want {
			t.Errorf("%s: want '%f', got '%f'", key, want, got)
		}
	}
	// Five action points for the one real action, plus the four percentile counters.
	if keys := exporter.keys(); len(keys) != len(wantValues)+4 {
		t.Errorf("expected only %d points, got %d: %v", len(wantValues)+4, len(keys), keys)
	}
	if _, err := exporter.get("action_processed.host_statistics"); err == nil {
		t.Error("percentile bucket must not create action points")
	}
}
