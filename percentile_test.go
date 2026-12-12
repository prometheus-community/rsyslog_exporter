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
