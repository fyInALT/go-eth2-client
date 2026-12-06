package all

import (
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
	if spec["CONSENSUS_PROFILE"] == "pq8288-87000095-sighash-v1" {
		spec[CurrentPQSpec] = uint64(1)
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
	if !found || enabled != 1 {
		return view, nil
	}
	switch view.(type) {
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
