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

package apitest_test

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/hex"
	"encoding/json"
	"io"
	nethttp "net/http"
	"net/http/httptest"
	"os"
	"testing"

	client "github.com/ethpandaops/go-eth2-client"
	"github.com/ethpandaops/go-eth2-client/api"
	ethhttp "github.com/ethpandaops/go-eth2-client/http"
	"github.com/ethpandaops/go-eth2-client/spec/all"
	"github.com/ethpandaops/go-eth2-client/spec/phase0"
	"github.com/ethpandaops/go-eth2-client/spec/pq"
	dynssz "github.com/pk910/dynamic-ssz"
	"github.com/stretchr/testify/require"
)

// Local tests always execute; they do not depend on HTTP_ADDRESS or the live
// http package's TestMain. Global codec selection is deliberately historical.
func TestNative022HTTPAgnosticSSZAndJSON(t *testing.T) {
	dynssz.SetGlobalSpecs(nil)
	t.Cleanup(func() { dynssz.SetGlobalSpecs(nil) })
	for _, preset := range []string{"minimal", "mainnet"} {
		raw, err := os.ReadFile("../../spec/pq/testdata/native022/" + preset + "/spec.json")
		require.NoError(t, err)
		var config map[string]any
		require.NoError(t, json.Unmarshal(raw, &config))
		all.ConfigureCurrentPQSSZ(config)
		ds := dynssz.NewDynSsz(config)
		for _, format := range []string{"ssz", "json"} {
			t.Run(preset+"/"+format, func(t *testing.T) {
				bodies := map[string][]byte{}
				values := map[string]any{"SignedBeaconBlock.pattern": &pq.SignedBeaconBlockV022{}, "BeaconState.pattern": &pq.BeaconStateV022{}, "PrivateSignedEnvelope.proof": &pq.SignedExecutionPayloadEnvelopePrivateV022{}}
				for name, value := range values {
					compressed, err := os.ReadFile("../../spec/pq/testdata/native022/" + preset + "/" + name + ".ssz.gz")
					require.NoError(t, err)
					reader, err := gzip.NewReader(bytes.NewReader(compressed))
					require.NoError(t, err)
					wire, err := io.ReadAll(reader)
					require.NoError(t, err)
					require.NoError(t, reader.Close())
					require.NoError(t, ds.UnmarshalSSZ(value, wire))
					bodies[name] = wire
					if format == "json" {
						data, err := json.Marshal(value)
						require.NoError(t, err)
						bodies[name] = append(append([]byte(`{"version":"pq","execution_optimistic":false,"data":`), data...), '}')
					}
				}
				srv := httptest.NewServer(nethttp.HandlerFunc(func(w nethttp.ResponseWriter, r *nethttp.Request) {
					w.Header().Set("Content-Type", "application/json")
					name := ""
					switch r.URL.Path {
					case "/eth/v1/node/version":
						_, _ = w.Write([]byte(`{"data":{"version":"native022-test"}}`))
						return
					case "/eth/v1/node/syncing":
						_, _ = w.Write([]byte(`{"data":{"is_syncing":false,"is_optimistic":false,"el_offline":false,"head_slot":"7","sync_distance":"0"}}`))
						return
					case "/eth/v1/beacon/headers/head":
						header := &pq.SignedBeaconBlockHeaderV022{Message: &phase0.BeaconBlockHeader{Slot: 7}, NativeXMSSSignature: values["SignedBeaconBlock.pattern"].(*pq.SignedBeaconBlockV022).NativeXMSSSignature}
						_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"root": phase0.Root{1}, "canonical": true, "header": header}})
						return
					case "/eth/v1/config/spec":
						_ = json.NewEncoder(w).Encode(map[string]any{"data": config})
						return
					case "/eth/v2/beacon/blocks/head":
						name = "SignedBeaconBlock.pattern"
					case "/eth/v2/debug/beacon/states/head":
						name = "BeaconState.pattern"
					case "/eth/v1/beacon/execution_payload_envelopes/head":
						name = "PrivateSignedEnvelope.proof"
					default:
						w.WriteHeader(404)
						return
					}
					w.Header().Set("Eth-Consensus-Version", "pq")
					if format == "ssz" {
						w.Header().Set("Content-Type", "application/octet-stream")
					}
					_, _ = w.Write(bodies[name])
				}))
				t.Cleanup(srv.Close)
				ctx, cancel := context.WithCancel(context.Background())
				t.Cleanup(cancel)
				service, err := ethhttp.New(ctx, ethhttp.WithAddress(srv.URL), ethhttp.WithCustomSpecSupport(true), ethhttp.WithEnforceJSON(format == "json"))
				require.NoError(t, err)
				header, err := service.(client.BeaconBlockHeadersProvider).BeaconBlockHeader(ctx, &api.BeaconBlockHeaderOpts{Block: "head"})
				require.NoError(t, err)
				require.Len(t, header.Data.Header.XMSSSignature, 1556)
				block, err := service.(client.SignedBeaconBlockProvider).AgnosticSignedBeaconBlock(ctx, &api.SignedBeaconBlockOpts{Block: "head"})
				require.NoError(t, err)
				state, err := service.(client.BeaconStateProvider).AgnosticBeaconState(ctx, &api.BeaconStateOpts{State: "head"})
				require.NoError(t, err)
				envelope, err := service.(client.ExecutionPayloadProvider).AgnosticSignedExecutionPayloadEnvelope(ctx, &api.SignedExecutionPayloadEnvelopeOpts{Block: "head"})
				require.NoError(t, err)
				for name, value := range map[string]any{"SignedBeaconBlock.pattern": block.Data, "BeaconState.pattern": state.Data, "PrivateSignedEnvelope.proof": envelope.Data} {
					encoded, err := ds.MarshalSSZ(value)
					require.NoError(t, err)
					direct, err := ds.MarshalSSZ(values[name])
					require.NoError(t, err)
					require.Equal(t, direct, encoded)
				}
				require.Equal(t, uint32(4660), envelope.Data.NativeXMSSSignature.LeafIndex())
				require.Equal(t, hex.EncodeToString(values["PrivateSignedEnvelope.proof"].(*pq.SignedExecutionPayloadEnvelopePrivateV022).Message.Payload.DependencyProof), hex.EncodeToString(envelope.Data.Message.Payload.DependencyProof))
				width := 32
				if preset == "minimal" {
					width = 8
				}
				require.Len(t, state.Data.PTCWindow[0], width)
			})
		}
	}
}
