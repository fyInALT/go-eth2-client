package gloas

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

func TestPayloadAttestationFromLighthouseJSON(t *testing.T) {
	payload := func(bits string) []byte {
		return []byte(fmt.Sprintf(`{
			"aggregation_bits":"0x%s",
			"data":{"beacon_block_root":"0x%s","slot":"112","payload_present":true,"blob_data_available":true},
			"signature":"0x%s"
		}`, bits, strings.Repeat("42", 32), strings.Repeat("00", 96)))
	}
	var got PayloadAttestation
	if err := json.Unmarshal(payload("80"+strings.Repeat("00", 62)+"01"), &got); err != nil {
		t.Fatal(err)
	}
	if got.AggregationBits[0] != 0x80 || got.AggregationBits[63] != 1 ||
		got.Data.Slot != 112 || !got.Data.PayloadPresent || !got.Data.BlobDataAvailable ||
		got.Data.BeaconBlockRoot[31] != 0x42 {
		t.Fatalf("unexpected payload attestation: %+v", got)
	}

	if err := json.Unmarshal(payload(strings.Repeat("00", 63)), &got); err == nil {
		t.Fatal("accepted the wrong PTC bitvector length")
	}
}
