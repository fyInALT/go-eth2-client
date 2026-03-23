// Copyright © 2024 Attestant Limited.
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package gloas

import (
	"errors"

	"github.com/attestantio/go-eth2-client/spec/altair"
	"github.com/attestantio/go-eth2-client/spec/capella"
	"github.com/attestantio/go-eth2-client/spec/electra"
	"github.com/attestantio/go-eth2-client/spec/phase0"
)

// BeaconBlockBody represents a beacon block body for Gloas fork.
// Key differences from Electra/Fulu:
// - No ExecutionPayload (replaced by SignedExecutionPayloadBid)
// - No BlobKZGCommitments (now in the bid)
// - No ExecutionRequests
// - Has SignedExecutionPayloadBid
// - Has PayloadAttestations
type BeaconBlockBody struct {
	RANDAOReveal              phase0.BLSSignature                    `json:"randao_reveal" ssz-size:"96"`
	ETH1Data                  *phase0.ETH1Data                       `json:"eth1_data"`
	Graffiti                  [32]byte                               `json:"graffiti" ssz-size:"32"`
	ProposerSlashings         []*phase0.ProposerSlashing             `json:"proposer_slashings" dynssz-max:"MAX_PROPOSER_SLASHINGS" ssz-max:"16"`
	AttesterSlashings         []*electra.AttesterSlashing            `json:"attester_slashings" dynssz-max:"MAX_ATTESTER_SLASHINGS_ELECTRA" ssz-max:"2"`
	Attestations              []*electra.Attestation                 `json:"attestations" dynssz-max:"MAX_ATTESTATIONS_ELECTRA" ssz-max:"128"`
	Deposits                  []*phase0.Deposit                      `json:"deposits" dynssz-max:"MAX_DEPOSITS" ssz-max:"16"`
	VoluntaryExits            []*phase0.SignedVoluntaryExit          `json:"voluntary_exits" dynssz-max:"MAX_VOLUNTARY_EXITS" ssz-max:"16"`
	SyncAggregate             *altair.SyncAggregate                  `json:"sync_aggregate"`
	BLSToExecutionChanges     []*capella.SignedBLSToExecutionChange  `json:"bls_to_execution_changes" dynssz-max:"MAX_BLS_TO_EXECUTION_CHANGES" ssz-max:"16"`
	SignedExecutionPayloadBid *SignedExecutionPayloadBid             `json:"signed_execution_payload_bid"`
	PayloadAttestations       []PayloadAttestation                   `json:"payload_attestations" dynssz-max:"MAX_PAYLOAD_ATTESTATIONS" ssz-max:"4"`
}

// BeaconBlockBodyHeze represents a beacon block body for Heze fork.
// Similar to Gloas but uses SignedExecutionPayloadBidHeze with InclusionListBits.
type BeaconBlockBodyHeze struct {
	RANDAOReveal                  phase0.BLSSignature                    `json:"randao_reveal" ssz-size:"96"`
	ETH1Data                      *phase0.ETH1Data                       `json:"eth1_data"`
	Graffiti                      [32]byte                               `json:"graffiti" ssz-size:"32"`
	ProposerSlashings             []*phase0.ProposerSlashing             `json:"proposer_slashings" dynssz-max:"MAX_PROPOSER_SLASHINGS" ssz-max:"16"`
	AttesterSlashings             []*electra.AttesterSlashing            `json:"attester_slashings" dynssz-max:"MAX_ATTESTER_SLASHINGS_ELECTRA" ssz-max:"2"`
	Attestations                  []*electra.Attestation                 `json:"attestations" dynssz-max:"MAX_ATTESTATIONS_ELECTRA" ssz-max:"128"`
	Deposits                      []*phase0.Deposit                      `json:"deposits" dynssz-max:"MAX_DEPOSITS" ssz-max:"16"`
	VoluntaryExits                []*phase0.SignedVoluntaryExit          `json:"voluntary_exits" dynssz-max:"MAX_VOLUNTARY_EXITS" ssz-max:"16"`
	SyncAggregate                 *altair.SyncAggregate                  `json:"sync_aggregate"`
	BLSToExecutionChanges         []*capella.SignedBLSToExecutionChange  `json:"bls_to_execution_changes" dynssz-max:"MAX_BLS_TO_EXECUTION_CHANGES" ssz-max:"16"`
	SignedExecutionPayloadBid     *SignedExecutionPayloadBidHeze         `json:"signed_execution_payload_bid"`
	PayloadAttestations           []PayloadAttestation                   `json:"payload_attestations" dynssz-max:"MAX_PAYLOAD_ATTESTATIONS" ssz-max:"4"`
}

// HashTreeRoot returns the hash tree root of the beacon block body.
// Note: This requires proper SSZ implementation. For now, returns an error.
func (b *BeaconBlockBody) HashTreeRoot() ([32]byte, error) {
	return [32]byte{}, errors.New("HashTreeRoot not implemented for Gloas block body - requires SSZ implementation")
}

// HashTreeRoot returns the hash tree root of the beacon block body.
// Note: This requires proper SSZ implementation. For now, returns an error.
func (b *BeaconBlockBodyHeze) HashTreeRoot() ([32]byte, error) {
	return [32]byte{}, errors.New("HashTreeRoot not implemented for Heze block body - requires SSZ implementation")
}