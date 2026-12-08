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
	"github.com/ethpandaops/go-eth2-client/spec/gloas"
	"github.com/ethpandaops/go-eth2-client/spec/pq"
	"github.com/pk910/dynamic-ssz/sszutils"
)

// CurrentPQSpec is an explicit local codec selector, not a new consensus field.
// It is enabled only for the separately identified private fresh-genesis profile.
const CurrentPQSpec = "ETH2030_PQ_CURRENT_SSZ"

// ConfigureCurrentPQSSZ preserves unknown/public profiles and historical PQ roots.
// Callers should apply it to the spec snapshot before constructing dynamic SSZ.
func ConfigureCurrentPQSSZ(spec map[string]any) {
	delete(spec, CurrentPQSpec)
	switch spec["CONSENSUS_PROFILE"] {
	case "pq8288-87000095-sighash-v1":
		spec[CurrentPQSpec] = uint64(1)
	case "eip8288-7188434f-pq780d3d1f-v1", "eip8288-7188434f-pq780d3d1f-il-v1":
		spec[CurrentPQSpec] = uint64(2)
	}
}

func currentPQView(view any, ds sszutils.DynamicSpecs) (any, error) {
	if ds == nil {
		return view, nil
	}
	found, enabled, err := ds.ResolveSpecValue(CurrentPQSpec)
	if err != nil {
		return nil, err
	}
	if !found || (enabled != 1 && enabled != 2) {
		return view, nil
	}
	if enabled == 2 {
		switch view.(type) {
		case *pq.BeaconState:
			return (*pq.BeaconStateV022)(nil), nil
		case *pq.BeaconBlockBody:
			return (*pq.BeaconBlockBodyV022)(nil), nil
		case *pq.BeaconBlock:
			return (*pq.BeaconBlockV022)(nil), nil
		case *pq.SignedBeaconBlock:
			return (*pq.SignedBeaconBlockV022)(nil), nil
		case *pq.Attestation:
			return (*pq.AttestationV022)(nil), nil
		case *pq.AggregateAndProof:
			return (*pq.AggregateAndProofV022)(nil), nil
		case *pq.SignedAggregateAndProof:
			return (*pq.SignedAggregateAndProofV022)(nil), nil
		case *pq.SignedExecutionPayloadBid:
			return (*pq.SignedExecutionPayloadBidV022)(nil), nil
		case *pq.SignedExecutionPayloadEnvelope:
			return (*pq.SignedExecutionPayloadEnvelopePrivateV022)(nil), nil
		}
	}
	switch view.(type) {
	case *gloas.ExecutionPayload:
		return (*pq.ExecutionPayloadCurrent)(nil), nil
	case *pq.BeaconState:
		return (*pq.BeaconStateCurrent)(nil), nil
	case *pq.BeaconBlockBody:
		return (*pq.BeaconBlockBodyCurrent)(nil), nil
	case *pq.BeaconBlock:
		return (*pq.BeaconBlockCurrent)(nil), nil
	case *pq.SignedBeaconBlock:
		return (*pq.SignedBeaconBlockCurrent)(nil), nil
	case *pq.ExecutionRequests:
		return (*pq.ExecutionRequestsCurrent)(nil), nil
	case *pq.ExecutionPayloadEnvelope:
		return (*pq.ExecutionPayloadEnvelopeCurrent)(nil), nil
	case *pq.SignedExecutionPayloadEnvelope:
		return (*pq.SignedExecutionPayloadEnvelopeCurrent)(nil), nil
	case *pq.IndexedAttestation:
		return (*pq.IndexedAttestationCurrent)(nil), nil
	case *pq.AttesterSlashing:
		return (*pq.AttesterSlashingCurrent)(nil), nil
	default:
		return view, nil
	}
}
