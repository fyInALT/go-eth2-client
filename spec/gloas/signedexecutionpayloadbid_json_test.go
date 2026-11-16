package gloas

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/attestantio/go-eth2-client/spec/phase0"
)

func TestSignedHezeBidAcceptsCurrentAndHistoricalJSON(t *testing.T) {
	zeroHash := "0x" + strings.Repeat("00", 32)
	message := map[string]any{
		"parent_block_hash": zeroHash, "parent_block_root": zeroHash,
		"block_hash": "0x" + strings.Repeat("00", 31) + "03", "prev_randao": zeroHash,
		"fee_recipient": "0x" + strings.Repeat("00", 20), "gas_limit": "30000000",
		"builder_index": "1", "slot": "33", "value": "0", "execution_payment": "0",
		"blob_kzg_commitments": []string{}, "inclusion_list_bits": "0x8787",
	}
	for _, field := range []string{"message", "message_heze"} {
		t.Run(field, func(t *testing.T) {
			wire, err := json.Marshal(map[string]any{field: message, "signature": phase0.BLSSignature{1}})
			if err != nil {
				t.Fatal(err)
			}
			var bid SignedExecutionPayloadBidHeze
			if err := json.Unmarshal(wire, &bid); err != nil {
				t.Fatal(err)
			}
			if bid.Message == nil || bid.Message.BlockHash != (phase0.Hash32{31: 3}) ||
				bid.Message.InclusionListBits != ([2]byte{0x87, 0x87}) || bid.Signature[0] != 1 {
				t.Fatalf("bid did not preserve its execution hash, signature and inclusion bits: %+v", bid)
			}
		})
	}
}
