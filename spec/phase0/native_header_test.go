package phase0_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/ethpandaops/go-eth2-client/spec/phase0"
	"github.com/stretchr/testify/require"
)

func TestHTTPHeaderRetainsBothXMSSFamiliesWithoutChangingBLSWire(t *testing.T) {
	header := &phase0.SignedBeaconBlockHeader{Message: &phase0.BeaconBlockHeader{Slot: 7}}
	for _, size := range []int{1556, 2404, 96} {
		wire := `{"message":{"slot":"7","proposer_index":"8","parent_root":"0x` + strings.Repeat("11", 32) + `","state_root":"0x` + strings.Repeat("22", 32) + `","body_root":"0x` + strings.Repeat("33", 32) + `"},"signature":"0x` + strings.Repeat("ab", size) + `"}`
		require.NoError(t, json.Unmarshal([]byte(wire), header))
		encoded, err := json.Marshal(header)
		require.NoError(t, err)
		require.Contains(t, string(encoded), strings.Repeat("ab", size))
		if size == 96 {
			require.Empty(t, header.XMSSSignature)
		} else {
			require.Len(t, header.XMSSSignature, size)
		}
		// Consumers requiring PQ SSZ use its separate typed container. Metadata
		// on this legacy type must never widen or alter the original SSZ codec.
		legacy, err := header.MarshalSSZ()
		require.NoError(t, err)
		require.Len(t, legacy, 112+96)
	}
	for _, size := range []int{95, 97, 1555, 1557, 2403, 2405} {
		data, err := json.Marshal(header)
		require.NoError(t, err)
		var value map[string]any
		require.NoError(t, json.Unmarshal(data, &value))
		value["signature"] = "0x" + strings.Repeat("ab", size)
		data, err = json.Marshal(value)
		require.NoError(t, err)
		require.Error(t, json.Unmarshal(data, &phase0.SignedBeaconBlockHeader{}))
	}
}
