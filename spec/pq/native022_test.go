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

package pq_test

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
	dynssz "github.com/pk910/dynamic-ssz"
	"github.com/stretchr/testify/require"
)

func nativeValue(name string) any {
	switch name {
	case "Attestation":
		return &pq.AttestationV022{}
	case "IndexedAttestation":
		return &pq.IndexedAttestationCurrent{}
	case "AttesterSlashing":
		return &pq.AttesterSlashingCurrent{}
	case "AggregateAndProof":
		return &pq.AggregateAndProofV022{}
	case "SignedAggregateAndProof":
		return &pq.SignedAggregateAndProofV022{}
	case "ExecutionRequests":
		return &pq.ExecutionRequestsCurrent{}
	case "SignedExecutionPayloadBid":
		return &pq.SignedExecutionPayloadBidV022{}
	case "ExecutionPayloadEnvelope":
		return &pq.ExecutionPayloadEnvelopeV022{}
	case "SignedExecutionPayloadEnvelope":
		return &pq.SignedExecutionPayloadEnvelopeV022{}
	case "BeaconBlockBody":
		return &pq.BeaconBlockBodyV022{}
	case "BeaconBlock":
		return &pq.BeaconBlockV022{}
	case "SignedBeaconBlock":
		return &pq.SignedBeaconBlockV022{}
	case "BeaconState":
		return &pq.BeaconStateV022{}
	default:
		panic("unknown frozen native encoding type")
	}
}

// Encoding-only, independently frozen by the unmodified780d3d1f Python spec.
// Invalid dummy signatures/proofs intentionally grant no cryptographic evidence.
func TestNative022ExactReferenceWireAndRoots(t *testing.T) {
	var manifest struct {
		Revision string `json:"revision"`
		Presets  map[string]map[string]struct {
			File       string `json:"file"`
			Length     int    `json:"length"`
			SHA256     string `json:"sha256"`
			GzipSHA256 string `json:"gzip_sha256"`
			Root       string `json:"root"`
		} `json:"presets"`
	}
	raw, err := os.ReadFile("testdata/native022/native-schema.json")
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(raw, &manifest))
	require.Equal(t, "780d3d1f6f2d70e54adf277ae124a53b95011bc2", manifest.Revision)
	count := 0
	for preset, cases := range manifest.Presets {
		var config map[string]any
		raw, err := os.ReadFile("testdata/native022/" + preset + "/spec.json")
		require.NoError(t, err)
		require.NoError(t, json.Unmarshal(raw, &config))
		ds := dynssz.NewDynSsz(config)
		for name, record := range cases {
			count++
			t.Run(preset+"/"+name, func(t *testing.T) {
				compressed, err := os.ReadFile("testdata/native022/" + record.File)
				require.NoError(t, err)
				sum := sha256.Sum256(compressed)
				require.Equal(t, record.GzipSHA256, hex.EncodeToString(sum[:]))
				reader, err := gzip.NewReader(bytes.NewReader(compressed))
				require.NoError(t, err)
				wire, err := io.ReadAll(io.LimitReader(reader, 16<<20))
				require.NoError(t, err)
				require.NoError(t, reader.Close())
				require.Len(t, wire, record.Length)
				sum = sha256.Sum256(wire)
				require.Equal(t, record.SHA256, hex.EncodeToString(sum[:]))
				typeName := strings.Split(name, ".")[0]
				value := nativeValue(typeName)
				require.NoError(t, ds.UnmarshalSSZ(value, wire))
				encoded, err := ds.MarshalSSZ(value)
				require.NoError(t, err)
				require.Equal(t, wire, encoded, "unmodified frozen SSZ")
				root, err := ds.HashTreeRoot(value)
				require.NoError(t, err)
				require.Equal(t, record.Root, "0x"+hex.EncodeToString(root[:]), "unmodified independent expected root")
				jsonWire, err := json.Marshal(value)
				require.NoError(t, err)
				restored := nativeValue(typeName)
				require.NoError(t, json.Unmarshal(jsonWire, restored))
				encoded, err = ds.MarshalSSZ(restored)
				require.NoError(t, err)
				require.Equal(t, wire, encoded, "JSON must preserve native SSZ")
			})
		}
	}
	require.Equal(t, 52, count)
}

func TestNative022MinimalCommitteePaddingRejected(t *testing.T) {
	var config map[string]any
	raw, err := os.ReadFile("testdata/native022/minimal/spec.json")
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(raw, &config))
	ds := dynssz.NewDynSsz(config)
	compressed, err := os.ReadFile("testdata/native022/minimal/Attestation.zero.ssz.gz")
	require.NoError(t, err)
	reader, err := gzip.NewReader(bytes.NewReader(compressed))
	require.NoError(t, err)
	wire, err := io.ReadAll(reader)
	require.NoError(t, err)
	require.NoError(t, reader.Close())
	value := &pq.AttestationV022{}
	require.NoError(t, ds.UnmarshalSSZ(value, wire))
	value.CommitteeBits[0] |= 0x80
	_, err = ds.MarshalSSZ(value)
	require.Error(t, err)
	_, err = ds.HashTreeRoot(value)
	require.Error(t, err)
	wire[132] |= 0x80
	require.Error(t, ds.UnmarshalSSZ(&pq.AttestationV022{}, wire))
}
