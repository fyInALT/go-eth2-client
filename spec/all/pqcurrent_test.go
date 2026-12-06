// Copyright © 2023 Attestant Limited.
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package all

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"testing"

	"github.com/ethpandaops/go-eth2-client/spec/version"
	dynssz "github.com/pk910/dynamic-ssz"
	"github.com/stretchr/testify/require"
)

func TestCurrentPQRealCLRootsAndBytes(t *testing.T) {
	configBytes, err := os.ReadFile("testdata/pq-current/spec.json")
	require.NoError(t, err)
	var config map[string]any
	require.NoError(t, json.Unmarshal(configBytes, &config))
	rootsBytes, err := os.ReadFile("testdata/pq-current/roots.json")
	require.NoError(t, err)
	var roots struct {
		StateRoot string `json:"state_root"`
		Blocks    []struct {
			File string `json:"file"`
			Root string `json:"root"`
		} `json:"blocks"`
	}
	require.NoError(t, json.Unmarshal(rootsBytes, &roots))
	ConfigureCurrentPQSSZ(config)
	ds := dynssz.NewDynSsz(config)
	dynssz.SetGlobalSpecs(config)
	t.Cleanup(func() { dynssz.SetGlobalSpecs(nil) })
	tests := []struct {
		name, path, expected string
	}{{"state", "genesis.ssz", roots.StateRoot}}
	for _, block := range roots.Blocks {
		tests = append(tests, struct{ name, path, expected string }{"block", block.File, block.Root})
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			raw, err := os.ReadFile("testdata/pq-current/" + test.path)
			require.NoError(t, err)
			var value any
			if test.name == "block" {
				value = &SignedBeaconBlock{Version: version.DataVersionPQ}
			} else {
				value = &BeaconState{Version: version.DataVersionPQ}
			}
			require.NoError(t, ds.UnmarshalSSZ(value, raw))
			encoded, err := ds.MarshalSSZ(value)
			require.NoError(t, err)
			require.Equal(t, raw, encoded, "must preserve the real CL wire bytes")
			jsonBytes, err := json.Marshal(value)
			require.NoError(t, err)
			require.NotContains(t, string(jsonBytes), "eth1_data")
			var restored any
			if test.name == "block" {
				restored = &SignedBeaconBlock{Version: version.DataVersionPQ}
			} else {
				restored = &BeaconState{Version: version.DataVersionPQ}
			}
			require.NoError(t, json.Unmarshal(jsonBytes, restored))
			restoredSSZ, err := ds.MarshalSSZ(restored)
			require.NoError(t, err)
			require.Equal(t, raw, restoredSSZ, "JSON conversion must retain the current layout and all requests")
			if block, ok := value.(*SignedBeaconBlock); ok {
				value = block.Message
			}
			root, err := ds.HashTreeRoot(value)
			require.NoError(t, err)
			require.Equal(t, test.expected, "0x"+hex.EncodeToString(root[:]), "unchanged CL-provided root")
		})
	}
}

func TestCurrentPQCodecSelectionIsExplicit(t *testing.T) {
	for _, profile := range []string{"", "pq", "pq-devnet-2", "unknown-private-profile"} {
		values := map[string]any{"CONSENSUS_PROFILE": profile, CurrentPQSpec: uint64(1)}
		ConfigureCurrentPQSSZ(values)
		require.NotContains(t, values, CurrentPQSpec)
	}
}

func TestCurrentPQRealPayloadEnvelopes(t *testing.T) {
	configBytes, err := os.ReadFile("testdata/pq-current/spec.json")
	require.NoError(t, err)
	var config map[string]any
	require.NoError(t, json.Unmarshal(configBytes, &config))
	ConfigureCurrentPQSSZ(config)
	ds := dynssz.NewDynSsz(config)
	dynssz.SetGlobalSpecs(config)
	t.Cleanup(func() { dynssz.SetGlobalSpecs(nil) })
	metadataBytes, err := os.ReadFile("testdata/pq-current/envelope-meta.json")
	require.NoError(t, err)
	var metadata []struct {
		Slot        uint64 `json:"slot"`
		MessageRoot string `json:"message_root"`
	}
	require.NoError(t, json.Unmarshal(metadataBytes, &metadata))
	for _, fixture := range metadata {
		t.Run(fmt.Sprint(fixture.Slot), func(t *testing.T) {
			path := fmt.Sprintf("testdata/pq-current/envelope-%d", fixture.Slot)
			raw, err := os.ReadFile(path + ".ssz")
			require.NoError(t, err)
			value := &SignedExecutionPayloadEnvelope{Version: version.DataVersionPQ}
			require.NoError(t, ds.UnmarshalSSZ(value, raw))
			encoded, err := ds.MarshalSSZ(value)
			require.NoError(t, err)
			require.Equal(t, raw, encoded)
			// The expected message roots were independently authenticated with
			// the live proposer's XMSS signature and the pinned native SDK.
			root, err := ds.HashTreeRoot(value.Message)
			require.NoError(t, err)
			require.Equal(t, fixture.MessageRoot, fmt.Sprintf("0x%x", root))
			apiJSON, err := os.ReadFile(path + ".json")
			require.NoError(t, err)
			fromJSON := &SignedExecutionPayloadEnvelope{Version: version.DataVersionPQ}
			require.NoError(t, json.Unmarshal(apiJSON, fromJSON))
			jsonSSZ, err := ds.MarshalSSZ(fromJSON)
			require.NoError(t, err)
			require.Equal(t, raw, jsonSSZ, "live JSON must preserve the private proof and signature")
			generatedJSON, err := json.Marshal(value)
			require.NoError(t, err)
			generated := &SignedExecutionPayloadEnvelope{Version: version.DataVersionPQ}
			require.NoError(t, json.Unmarshal(generatedJSON, generated))
			generatedSSZ, err := ds.MarshalSSZ(generated)
			require.NoError(t, err)
			require.Equal(t, raw, generatedSSZ)
			value.Message.Payload.DependencyProof = make([]byte, 1048577)
			_, err = ds.MarshalSSZ(value)
			require.Error(t, err, "the private ByteList bound must be enforced")
		})
	}
}
