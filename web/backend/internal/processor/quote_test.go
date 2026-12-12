package processor

import (
	"net/http"
	"reflect"
	"testing"
)

func TestParseStockCodes(t *testing.T) {
	codes, errDetail := parseStockCodes(" 2330, 0050,2330,00631l,,00400A ")
	if errDetail != nil {
		t.Fatalf("unexpected error: %s", errDetail.Detail)
	}
	if want := []string{"2330", "0050", "00631L", "00400A"}; !reflect.DeepEqual(codes, want) {
		t.Fatalf("got %v, want %v", codes, want)
	}

	for _, raw := range []string{"", " , ", "233", "2330;0050", "ABCD", "2330,12345678"} {
		if _, errDetail := parseStockCodes(raw); errDetail == nil || errDetail.HttpStatus != http.StatusBadRequest {
			t.Errorf("parseStockCodes(%q) should be a 400", raw)
		}
	}
}

func TestParseStockCode(t *testing.T) {
	if code, errDetail := parseStockCode(" 00631l "); errDetail != nil || code != "00631L" {
		t.Fatalf("got %q, %v", code, errDetail)
	}
	for _, raw := range []string{"", "23", "2330,0050", "../x"} {
		if _, errDetail := parseStockCode(raw); errDetail == nil || errDetail.HttpStatus != http.StatusBadRequest {
			t.Errorf("parseStockCode(%q) should be a 400", raw)
		}
	}
}
