// Copyright 2026 Criticality Score Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     https://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package signalio

import (
	"bytes"
	"encoding/csv"
	"strconv"
	"sync"
	"testing"
)

func TestCSVWriterConcurrentFirstWrite(t *testing.T) {
	const workers = 16
	var buf bytes.Buffer
	writer := CSVWriter(&buf, nil, "id")
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			if err := writer.WriteSignals(nil, Field{Key: "id", Value: i}); err != nil {
				t.Errorf("write %d: %v", i, err)
			}
		}()
	}
	close(start)
	wg.Wait()

	rows, err := csv.NewReader(&buf).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != workers+1 || len(rows[0]) != 1 || rows[0][0] != "id" {
		t.Fatalf("want one id header and %d records, got %v", workers, rows)
	}
	var seen [workers]bool
	for _, row := range rows[1:] {
		id, err := strconv.Atoi(row[0])
		if err != nil || id < 0 || id >= workers || seen[id] {
			t.Fatalf("unexpected or duplicate record: %v", row)
		}
		seen[id] = true
	}
}
