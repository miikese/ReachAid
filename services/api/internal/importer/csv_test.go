package importer

import (
	"strings"
	"testing"
)

const header = "source_record_id,facility_name,facility_identifier,facility_category,ownership,state,lga,city,public_address,phone,website,service_description\n"
const fixture = "fixture-1, TEST Fixture Facility ,fixture-public-1,Clinic,private,Benue,Otukpo,Otukpo,TEST public address,,https://example.test,Fictional authorized import test record only\n"

func TestCSVValidationAndDuplicates(t *testing.T) {
	rows, e := (CSV{}).Read(strings.NewReader(header + fixture))
	if e != nil || len(rows) != 1 || rows[0].Name != "TEST Fixture Facility" {
		t.Fatal(rows, e)
	}
	for _, input := range []string{header, header + fixture + fixture, header + strings.Replace(fixture, "https://example.test", "javascript:alert(1)", 1), header + strings.Replace(fixture, ",private,", ",invalid,", 1), strings.Replace(header, "source_record_id", "bad", 1) + fixture} {
		if _, e = (CSV{}).Read(strings.NewReader(input)); e == nil {
			t.Fatal("invalid import accepted")
		}
	}
}
