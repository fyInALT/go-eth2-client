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
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/ethpandaops/go-eth2-client/spec/pq"
	"github.com/ethpandaops/go-eth2-client/spec/version"
	dynssz "github.com/pk910/dynamic-ssz"
	"github.com/stretchr/testify/require"
)

func nativeAllValue(name string) any {
	switch name {
	case "Attestation":
		return &Attestation{Version: version.DataVersionPQ}
	case "IndexedAttestation":
		return &IndexedAttestation{Version: version.DataVersionPQ}
	case "AttesterSlashing":
		return &AttesterSlashing{Version: version.DataVersionPQ}
	case "AggregateAndProof":
		return &AggregateAndProof{Version: version.DataVersionPQ}
	case "SignedAggregateAndProof":
		return &SignedAggregateAndProof{Version: version.DataVersionPQ}
	case "ExecutionRequests":
		return &ExecutionRequests{Version: version.DataVersionPQ}
	case "SignedExecutionPayloadBid":
		return &SignedExecutionPayloadBid{Version: version.DataVersionPQ}
	case "BeaconBlockBody":
		return &BeaconBlockBody{Version: version.DataVersionPQ}
	case "BeaconBlock":
		return &BeaconBlock{Version: version.DataVersionPQ}
	case "SignedBeaconBlock":
		return &SignedBeaconBlock{Version: version.DataVersionPQ}
	case "BeaconState":
		return &BeaconState{Version: version.DataVersionPQ}
	default:
		panic("unknown native all view")
	}
}

// All 44 block/state/attestation/request views have identical reference encodings.
// Private envelopes deliberately add the 20th payload field and have separate oracles.
func TestNative022AgnosticExactReferenceWireAndRoots(t *testing.T) {
	var manifest struct {
		Presets map[string]map[string]struct {
			File   string
			Length int
			SHA256 string
			Root   string
		}
	}
	raw, err := os.ReadFile("../pq/testdata/native022/native-schema.json")
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(raw, &manifest))
	count := 0
	for preset, cases := range manifest.Presets {
		raw, err := os.ReadFile("../pq/testdata/native022/" + preset + "/spec.json")
		require.NoError(t, err)
		var config map[string]any
		require.NoError(t, json.Unmarshal(raw, &config))
		ConfigureCurrentPQSSZ(config)
		require.Equal(t, uint64(2), config[CurrentPQSpec])
		ds := dynssz.NewDynSsz(config)
		dynssz.SetGlobalSpecs(config)
		t.Cleanup(func() { dynssz.SetGlobalSpecs(nil) })
		for name, record := range cases {
			typeName := strings.Split(name, ".")[0]
			if typeName == "ExecutionPayloadEnvelope" || typeName == "SignedExecutionPayloadEnvelope" {
				continue
			}
			count++
			t.Run(preset+"/"+name, func(t *testing.T) {
				raw, err := os.ReadFile("../pq/testdata/native022/" + record.File)
				require.NoError(t, err)
				reader, err := gzip.NewReader(bytes.NewReader(raw))
				require.NoError(t, err)
				wire, err := io.ReadAll(reader)
				require.NoError(t, err)
				require.NoError(t, reader.Close())
				require.Len(t, wire, record.Length)
				sum := sha256.Sum256(wire)
				require.Equal(t, record.SHA256, hex.EncodeToString(sum[:]))
				value := nativeAllValue(typeName)
				require.NoError(t, ds.UnmarshalSSZ(value, wire))
				encoded, err := ds.MarshalSSZ(value)
				require.NoError(t, err)
				require.Equal(t, wire, encoded)
				root, err := ds.HashTreeRoot(value)
				require.NoError(t, err)
				require.Equal(t, record.Root, "0x"+hex.EncodeToString(root[:]))
				jsonWire, err := json.Marshal(value)
				require.NoError(t, err)
				restored := nativeAllValue(typeName)
				require.NoError(t, json.Unmarshal(jsonWire, restored))
				encoded, err = ds.MarshalSSZ(restored)
				require.NoError(t, err)
				require.Equal(t, wire, encoded)
				root, err = ds.HashTreeRoot(restored)
				require.NoError(t, err)
				require.Equal(t, record.Root, "0x"+hex.EncodeToString(root[:]))
			})
		}
	}
	require.Equal(t, 44, count)
}

func TestNative022SelectorAndSignatureBoundaries(t *testing.T) {
	t.Cleanup(func() { dynssz.SetGlobalSpecs(nil) })
	for _, profile := range []string{"eip8288-7188434f-pq780d3d1f-v1", "eip8288-7188434f-pq780d3d1f-il-v1"} {
		config := map[string]any{"CONSENSUS_PROFILE": profile, CurrentPQSpec: uint64(1)}
		ConfigureCurrentPQSSZ(config)
		require.Equal(t, uint64(2), config[CurrentPQSpec])
		dynssz.SetGlobalSpecs(config)
		value := &SignedBeaconBlock{Version: version.DataVersionPQ}
		for _, size := range []int{96, 1555, 1557, 2404} {
			err := json.Unmarshal([]byte(`{"message":null,"signature":"0x`+strings.Repeat("00", size)+`"}`), value)
			require.Error(t, err, "wrong signature size%d must not be padded or truncated", size)
		}
		require.NoError(t, json.Unmarshal([]byte(`{"message":null,"signature":"0x`+strings.Repeat("00", 1556)+`"}`), value))
		require.True(t, value.NativeXMSSSignature.IsZero())
	}
	dynssz.SetGlobalSpecs(nil)
	var signature pq.XMSSSignatureV022
	copy(signature[:4], []byte{0x78, 0x56, 0x34, 0x12})
	require.Equal(t, uint32(0x12345678), signature.LeafIndex())
	for _, profile := range []string{"pq", "", "eip8288-7188434f-leanvm022-v1", "unknown"} {
		config := map[string]any{"CONSENSUS_PROFILE": profile, CurrentPQSpec: uint64(2)}
		ConfigureCurrentPQSSZ(config)
		require.NotContains(t, config, CurrentPQSpec)
	}
}

func TestNative022PrivateEnvelopesExactIndependentRoots(t *testing.T) {
	var manifest struct {
		Presets map[string]map[string]struct {
			File        string
			Root        string
			MessageRoot string `json:"message_root"`
			Proof       string
			Leaf        uint32
		}
	}
	raw, err := os.ReadFile("../pq/testdata/native022/private-schema.json")
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(raw, &manifest))
	t.Cleanup(func() { dynssz.SetGlobalSpecs(nil) })
	count := 0
	for preset, cases := range manifest.Presets {
		raw, err := os.ReadFile("../pq/testdata/native022/" + preset + "/spec.json")
		require.NoError(t, err)
		var config map[string]any
		require.NoError(t, json.Unmarshal(raw, &config))
		ConfigureCurrentPQSSZ(config)
		ds := dynssz.NewDynSsz(config)
		dynssz.SetGlobalSpecs(config)
		for name, record := range cases {
			count++
			t.Run(preset+"/"+name, func(t *testing.T) {
				compressed, err := os.ReadFile("../pq/testdata/native022/" + record.File)
				require.NoError(t, err)
				reader, err := gzip.NewReader(bytes.NewReader(compressed))
				require.NoError(t, err)
				wire, err := io.ReadAll(reader)
				require.NoError(t, err)
				require.NoError(t, reader.Close())
				direct := &pq.SignedExecutionPayloadEnvelopePrivateV022{}
				require.NoError(t, ds.UnmarshalSSZ(direct, wire))
				value := &SignedExecutionPayloadEnvelope{Version: version.DataVersionPQ}
				require.NoError(t, ds.UnmarshalSSZ(value, wire))
				encoded, err := ds.MarshalSSZ(value)
				require.NoError(t, err)
				require.Equal(t, wire, encoded)
				root, err := ds.HashTreeRoot(value)
				require.NoError(t, err)
				require.Equal(t, record.Root, "0x"+hex.EncodeToString(root[:]))
				root, err = ds.HashTreeRoot(value.Message)
				require.NoError(t, err)
				require.Equal(t, record.MessageRoot, "0x"+hex.EncodeToString(root[:]))
				require.Equal(t, record.Proof, "0x"+hex.EncodeToString(value.Message.Payload.DependencyProof))
				require.Equal(t, record.Leaf, value.NativeXMSSSignature.LeafIndex())
				jsonWire, err := json.Marshal(value)
				require.NoError(t, err)
				restored := &SignedExecutionPayloadEnvelope{Version: version.DataVersionPQ}
				require.NoError(t, json.Unmarshal(jsonWire, restored))
				encoded, err = ds.MarshalSSZ(restored)
				require.NoError(t, err)
				require.Equal(t, wire, encoded)
				// Historical and pure19-field codecs must reject this private wire.
				require.Error(t, ds.UnmarshalSSZ(&pq.SignedExecutionPayloadEnvelope{}, wire))
				require.Error(t, ds.UnmarshalSSZ(&pq.SignedExecutionPayloadEnvelopeV022{}, wire))
			})
		}
	}
	require.Equal(t, 4, count)
}
