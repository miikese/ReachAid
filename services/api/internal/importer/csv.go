// Package importer accepts authorized source exports; it never crawls a registry.
package importer

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"io"
	"regexp"
	"strings"
	"unicode/utf8"

	"reachaid/api/internal/directory"
)

type Facility struct{ Name, Identifier, Category, Ownership, State, LGA, City, Address, Phone, Website, Description, SourceRecordID string }
type Adapter interface {
	Read(io.Reader) ([]Facility, error)
}
type CSV struct{}

var columns = []string{"source_record_id", "facility_name", "facility_identifier", "facility_category", "ownership", "state", "lga", "city", "public_address", "phone", "website", "service_description"}

func Normalize(s string) string { return strings.Join(strings.Fields(s), " ") }
func (CSV) Read(input io.Reader) ([]Facility, error) {
	data, e := io.ReadAll(io.LimitReader(input, 1024*1024+1))
	if e != nil || len(data) > 1024*1024 || !utf8.Valid(data) {
		return nil, fmt.Errorf("CSV must be valid UTF-8 and at most 1 MiB")
	}
	r := csv.NewReader(bytes.NewReader(data))
	r.FieldsPerRecord = len(columns)
	header, e := r.Read()
	if e != nil {
		return nil, fmt.Errorf("missing CSV header")
	}
	for i, c := range columns {
		if header[i] != c {
			return nil, fmt.Errorf("CSV column %d must be %s", i+1, c)
		}
	}
	facilities := []Facility{}
	seen := map[string]bool{}
	for line := 2; ; line++ {
		values, e := r.Read()
		if e == io.EOF {
			break
		}
		if e != nil {
			return nil, fmt.Errorf("invalid CSV row %d", line)
		}
		if len(facilities) >= 200 {
			return nil, fmt.Errorf("at most 200 facilities per batch")
		}
		for i, v := range values {
			values[i] = Normalize(v)
			if len(values[i]) > 3000 {
				return nil, fmt.Errorf("row %d contains an oversized field", line)
			}
		}
		f := Facility{SourceRecordID: values[0], Name: values[1], Identifier: values[2], Category: values[3], Ownership: values[4], State: values[5], LGA: values[6], City: values[7], Address: values[8], Phone: values[9], Website: values[10], Description: values[11]}
		if directory.Required(f.SourceRecordID, 1, 100) != nil || directory.Required(f.Name, 3, 160) != nil || directory.Required(f.Category, 2, 100) != nil || directory.Required(f.State, 2, 100) != nil || directory.Required(f.LGA, 2, 100) != nil || directory.Required(f.City, 2, 100) != nil || directory.Required(f.Address, 5, 300) != nil || directory.Required(f.Description, 15, 3000) != nil || len(f.Identifier) > 100 || len(f.Website) > 1000 || !directory.SafeURL(f.Website) {
			return nil, fmt.Errorf("row %d has invalid required fields or HTTPS website", line)
		}
		if f.Ownership != "public" && f.Ownership != "private" && f.Ownership != "nonprofit" && f.Ownership != "unknown" {
			return nil, fmt.Errorf("row %d has unsupported ownership", line)
		}
		if f.Phone != "" && !regexp.MustCompile(`^\+[1-9][0-9]{6,14}$`).MatchString(f.Phone) {
			return nil, fmt.Errorf("row %d requires an international phone", line)
		}
		key := strings.ToLower(f.Name + "|" + f.State + "|" + f.LGA + "|" + f.City)
		if seen[f.SourceRecordID] || seen[key] {
			return nil, fmt.Errorf("duplicate facility or source ID at row %d", line)
		}
		seen[f.SourceRecordID] = true
		seen[key] = true
		facilities = append(facilities, f)
	}
	if len(facilities) == 0 {
		return nil, fmt.Errorf("CSV contains no facility rows")
	}
	return facilities, nil
}
