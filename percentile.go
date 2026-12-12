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

import (
	"encoding/json"
	"fmt"
)

// percentile stat lines arrive from rsyslog 8.2204 and later with the origin
// "percentile". They carry the same values map as dynstats, and an empty map
// when no bucket has been filled yet.
type percentile struct {
	Name   string           `json:"name"`
	Origin string           `json:"origin"`
	Values map[string]int64 `json:"values"`
}

func newPercentileFromJSON(b []byte) (*percentile, error) {
	var pstat percentile
	err := json.Unmarshal(b, &pstat)
	if err != nil {
		return nil, fmt.Errorf("error decoding percentile stat `%v`: %v", string(b), err)
	}
	return &pstat, nil
}

func (i *percentile) toPoints() []*point {
	points := make([]*point, 0, len(i.Values))

	for name, value := range i.Values {
		points = append(points, &point{
			Name:        fmt.Sprintf("percentile_%s", i.Name),
			Type:        counter,
			Value:       value,
			Description: fmt.Sprintf("percentile statistic bucket %s", i.Name),
			LabelName:   "counter",
			LabelValue:  name,
		})
	}

	return points
}
