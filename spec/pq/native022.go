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

// Native PQ780d3d1f / SDK022 schema. Historical types remain unchanged.
package pq

import (
	"encoding/binary"

	bitfield "github.com/OffchainLabs/go-bitfield"
	"github.com/ethpandaops/go-eth2-client/spec/altair"
	"github.com/ethpandaops/go-eth2-client/spec/capella"
	"github.com/ethpandaops/go-eth2-client/spec/electra"
	"github.com/ethpandaops/go-eth2-client/spec/gloas"
	"github.com/ethpandaops/go-eth2-client/spec/phase0"
)

const XMSSSignatureSizeV022 = 1556

// XMSSSignatureV022 always carries the actual SDK022 leaf. It is never widened
// to the historical 2404-byte signature or derived from a slot.
type XMSSSignatureV022 [XMSSSignatureSizeV022]byte

func (s *XMSSSignatureV022) LeafIndex() uint32 { return binary.LittleEndian.Uint32(s[:4]) }
func (s *XMSSSignatureV022) IsZero() bool      { return *s == XMSSSignatureV022{} }

type SignedBeaconBlockHeaderV022 struct {
	Message             *phase0.BeaconBlockHeader `json:"message"`
	NativeXMSSSignature XMSSSignatureV022         `json:"signature" ssz-size:"1556"`
}
type ProposerSlashingV022 struct {
	SignedHeader1 *SignedBeaconBlockHeaderV022 `json:"signed_header_1"`
	SignedHeader2 *SignedBeaconBlockHeaderV022 `json:"signed_header_2"`
}
type ValidatorPreregistrationV022 struct {
	PublicKey             XMSSPubKey   `json:"pubkey" ssz-size:"32"`
	WithdrawalCredentials []byte       `json:"withdrawal_credentials" ssz-size:"32"`
	VRFRoot               phase0.Root  `json:"vrf_root" ssz-size:"32"`
	ExpiryEpoch           phase0.Epoch `json:"expiry_epoch"`
}
type BuilderPreregistrationV022 struct {
	PublicKey             XMSSPubKey   `json:"pubkey" ssz-size:"32"`
	WithdrawalCredentials []byte       `json:"withdrawal_credentials" ssz-size:"32"`
	ExpiryEpoch           phase0.Epoch `json:"expiry_epoch"`
}

// Minimal has four committees, so its bitvector occupies one byte. Use ceil
// division; truncating MAX_COMMITTEES_PER_SLOT_PQ/8 would allocate zero bytes.
type AttestationV022 struct {
	AggregationBits bitfield.Bitlist        `ssz-index:"0" json:"aggregation_bits" ssz-type:"progressive-bitlist"`
	Data            *phase0.AttestationData `ssz-index:"1" json:"data"`
	CommitteeBits   bitfield.Bitvector64    `ssz-index:"3" ssz-type:"bitvector" dynssz-bitsize:"MAX_COMMITTEES_PER_SLOT_PQ" json:"committee_bits" ssz-bitsize:"16"`
}
type AggregateAndProofV022 struct {
	AggregatorIndex phase0.ValidatorIndex `json:"aggregator_index"`
	Aggregate       *AttestationV022      `json:"aggregate"`
	Proof           []byte                `dynssz-max:"MAX_STARK_PROOF_SIZE" json:"proof" ssz-max:"1048576"`
}
type SignedAggregateAndProofV022 struct {
	Message             *AggregateAndProofV022 `json:"message"`
	NativeXMSSSignature XMSSSignatureV022      `json:"signature" ssz-size:"1556"`
}
type SingleAttestationV022 struct {
	CommitteeIndex      phase0.CommitteeIndex   `json:"committee_index"`
	AttesterIndex       phase0.ValidatorIndex   `json:"attester_index"`
	Data                *phase0.AttestationData `json:"data"`
	NativeXMSSSignature XMSSSignatureV022       `json:"signature" ssz-size:"1556"`
}
type PayloadAttestationMessageV022 struct {
	ValidatorIndex      phase0.ValidatorIndex         `json:"validator_index"`
	Data                *gloas.PayloadAttestationData `json:"data"`
	NativeXMSSSignature XMSSSignatureV022             `json:"signature" ssz-size:"1556"`
}
type SignedExecutionPayloadBidV022 struct {
	Message             *gloas.ExecutionPayloadBid `json:"message"`
	NativeXMSSSignature XMSSSignatureV022          `json:"signature" ssz-size:"1556"`
}
type BeaconBlockBodyV022 struct {
	VRFReveal                   VRFProof                       `ssz-index:"0" json:"randao_reveal" ssz-size:"32,32"`
	Graffiti                    [32]byte                       `ssz-index:"2" json:"graffiti"`
	NativeXMSSProposerSlashings []*ProposerSlashingV022        `ssz-index:"3" json:"proposer_slashings" ssz-type:"progressive-list"`
	AttesterSlashings           []*AttesterSlashingCurrent     `ssz-index:"4" json:"attester_slashings" ssz-type:"progressive-list"`
	Attestations                []*AttestationV022             `ssz-index:"5" json:"attestations" ssz-type:"progressive-list"`
	SignedExecutionPayloadBid   *SignedExecutionPayloadBidV022 `ssz-index:"10" json:"signed_execution_payload_bid"`
	ParentExecutionRequests     *ExecutionRequestsCurrent      `ssz-index:"12" json:"parent_execution_requests"`
	AttestationProof            []byte                         `ssz-index:"13" dynssz-max:"MAX_STARK_PROOF_SIZE" json:"proof" ssz-max:"1048576"`
}
type BeaconBlockV022 struct {
	Slot          phase0.Slot           `json:"slot"`
	ProposerIndex phase0.ValidatorIndex `json:"proposer_index"`
	ParentRoot    phase0.Root           `json:"parent_root" ssz-size:"32"`
	StateRoot     phase0.Root           `json:"state_root" ssz-size:"32"`
	Body          *BeaconBlockBodyV022  `json:"body"`
}
type SignedBeaconBlockV022 struct {
	Message             *BeaconBlockV022  `json:"message"`
	NativeXMSSSignature XMSSSignatureV022 `json:"signature" ssz-size:"1556"`
}

// ExecutionPayloadEnvelopeV022 is the unextended 19-field reference payload.
// The private 8288 envelope remains a separate type carrying the 20th proof field.
type ExecutionPayloadEnvelopeV022 struct {
	Payload               *gloas.ExecutionPayload   `ssz-index:"0" json:"payload"`
	ExecutionRequests     *ExecutionRequestsCurrent `ssz-index:"1" json:"execution_requests"`
	BuilderIndex          gloas.BuilderIndex        `ssz-index:"2" json:"builder_index"`
	BeaconBlockRoot       phase0.Root               `ssz-index:"3" json:"beacon_block_root"`
	ParentBeaconBlockRoot phase0.Root               `ssz-index:"4" json:"parent_beacon_block_root"`
}
type SignedExecutionPayloadEnvelopePrivateV022 struct {
	Message             *ExecutionPayloadEnvelopeCurrent `json:"message"`
	NativeXMSSSignature XMSSSignatureV022                `json:"signature" ssz-size:"1556"`
}
type SignedExecutionPayloadEnvelopeV022 struct {
	Message             *ExecutionPayloadEnvelopeV022 `json:"message"`
	NativeXMSSSignature XMSSSignatureV022             `json:"signature" ssz-size:"1556"`
}

type BeaconStateV022 struct {
	GenesisTime                     uint64                              `ssz-index:"0" json:"genesis_time"`
	GenesisValidatorsRoot           phase0.Root                         `ssz-index:"1" json:"genesis_validators_root" ssz-size:"32"`
	Slot                            phase0.Slot                         `ssz-index:"2" json:"slot"`
	Fork                            *phase0.Fork                        `ssz-index:"3" json:"fork"`
	LatestBlockHeader               *phase0.BeaconBlockHeader           `ssz-index:"4" json:"latest_block_header"`
	BlockRoots                      []phase0.Root                       `ssz-index:"5" dynssz-size:"SLOTS_PER_HISTORICAL_ROOT,32" json:"block_roots" ssz-size:"8192,32"`
	StateRoots                      []phase0.Root                       `ssz-index:"6" dynssz-size:"SLOTS_PER_HISTORICAL_ROOT,32" json:"state_roots" ssz-size:"8192,32"`
	HistoricalRoots                 []phase0.Root                       `ssz-index:"7" json:"historical_roots" ssz-max:"16777216" ssz-size:"?,32"`
	XMSSValidators                  []*Validator                        `ssz-index:"11" json:"validators" ssz-type:"progressive-list"`
	Balances                        []phase0.Gwei                       `ssz-index:"12" json:"balances" ssz-type:"progressive-list"`
	RANDAOMixes                     []phase0.Root                       `ssz-index:"13" dynssz-size:"EPOCHS_PER_HISTORICAL_VECTOR,32" json:"randao_mixes" ssz-size:"65536,32"`
	Slashings                       []phase0.Gwei                       `ssz-index:"14" dynssz-size:"EPOCHS_PER_SLASHINGS_VECTOR" json:"slashings" ssz-size:"8192"`
	PreviousEpochParticipation      []altair.ParticipationFlags         `ssz-index:"15" json:"previous_epoch_participation" ssz-type:"progressive-list"`
	CurrentEpochParticipation       []altair.ParticipationFlags         `ssz-index:"16" json:"current_epoch_participation" ssz-type:"progressive-list"`
	JustificationBits               bitfield.Bitvector4                 `ssz-index:"17" json:"justification_bits" ssz-size:"1"`
	PreviousJustifiedCheckpoint     *phase0.Checkpoint                  `ssz-index:"18" json:"previous_justified_checkpoint"`
	CurrentJustifiedCheckpoint      *phase0.Checkpoint                  `ssz-index:"19" json:"current_justified_checkpoint"`
	FinalizedCheckpoint             *phase0.Checkpoint                  `ssz-index:"20" json:"finalized_checkpoint"`
	InactivityScores                []uint64                            `ssz-index:"21" json:"inactivity_scores" ssz-type:"progressive-list"`
	LatestBlockHash                 phase0.Hash32                       `ssz-index:"24" json:"latest_block_hash" ssz-size:"32"`
	NextWithdrawalIndex             capella.WithdrawalIndex             `ssz-index:"25" json:"next_withdrawal_index"`
	NextWithdrawalValidatorIndex    phase0.ValidatorIndex               `ssz-index:"26" json:"next_withdrawal_validator_index"`
	HistoricalSummaries             []*capella.HistoricalSummary        `ssz-index:"27" json:"historical_summaries" ssz-max:"16777216"`
	DepositBalanceToConsume         phase0.Gwei                         `ssz-index:"29" json:"deposit_balance_to_consume"`
	ExitBalanceToConsume            phase0.Gwei                         `ssz-index:"30" json:"exit_balance_to_consume"`
	EarliestExitEpoch               phase0.Epoch                        `ssz-index:"31" json:"earliest_exit_epoch"`
	ConsolidationBalanceToConsume   phase0.Gwei                         `ssz-index:"32" json:"consolidation_balance_to_consume"`
	EarliestConsolidationEpoch      phase0.Epoch                        `ssz-index:"33" json:"earliest_consolidation_epoch"`
	PendingDeposits                 []*electra.PendingDeposit           `ssz-index:"34" json:"pending_deposits" ssz-type:"progressive-list"`
	PendingPartialWithdrawals       []*electra.PendingPartialWithdrawal `ssz-index:"35" json:"pending_partial_withdrawals" ssz-type:"progressive-list"`
	PendingConsolidations           []*electra.PendingConsolidation     `ssz-index:"36" json:"pending_consolidations" ssz-type:"progressive-list"`
	ProposerLookahead               []phase0.ValidatorIndex             `ssz-index:"37" dynssz-size:"(MIN_SEED_LOOKAHEAD+1)*SLOTS_PER_EPOCH" json:"proposer_lookahead" ssz-size:"64"`
	XMSSBuilders                    []*Builder                          `ssz-index:"38" json:"builders" ssz-type:"progressive-list"`
	NextWithdrawalBuilderIndex      gloas.BuilderIndex                  `ssz-index:"39" json:"next_withdrawal_builder_index"`
	ExecutionPayloadAvailability    []uint8                             `ssz-index:"40" dynssz-size:"SLOTS_PER_HISTORICAL_ROOT/8" json:"execution_payload_availability" ssz-size:"1024"`
	BuilderPendingPayments          []*gloas.BuilderPendingPayment      `ssz-index:"41" dynssz-size:"SLOTS_PER_EPOCH*2" json:"builder_pending_payments" ssz-size:"64"`
	BuilderPendingWithdrawals       []*gloas.BuilderPendingWithdrawal   `ssz-index:"42" json:"builder_pending_withdrawals" ssz-type:"progressive-list"`
	LatestExecutionPayloadBid       *gloas.ExecutionPayloadBid          `ssz-index:"43" json:"latest_execution_payload_bid"`
	PayloadExpectedWithdrawals      []*capella.Withdrawal               `ssz-index:"44" json:"payload_expected_withdrawals" ssz-type:"progressive-list"`
	PTCWindow                       [][]phase0.ValidatorIndex           `ssz-index:"45" dynssz-size:"(2+MIN_SEED_LOOKAHEAD)*SLOTS_PER_EPOCH,PTC_SIZE_PQ" json:"ptc_window" ssz-size:"96,32"`
	NativeValidatorPreregistrations []*ValidatorPreregistrationV022     `ssz-index:"48" json:"validator_preregistrations" ssz-type:"progressive-list"`
	NativeBuilderPreregistrations   []*BuilderPreregistrationV022       `ssz-index:"49" json:"builder_preregistrations" ssz-type:"progressive-list"`
	AggregationCommitteeWindow      [][][]phase0.ValidatorIndex         `ssz-index:"50" dynssz-size:"(2+MIN_SEED_LOOKAHEAD)*SLOTS_PER_EPOCH" json:"aggregation_committee_window" ssz-size:"96" ssz-type:"vector,progressive-list,progressive-list"` //nolint:revive
}

func (v *SignedBeaconBlockHeaderV022) MarshalJSON() ([]byte, error) { return marshalStruct(v) }
func (v *SignedBeaconBlockHeaderV022) UnmarshalJSON(data []byte) error {
	return unmarshalStruct(data, v)
}

func (v *ProposerSlashingV022) MarshalJSON() ([]byte, error)    { return marshalStruct(v) }
func (v *ProposerSlashingV022) UnmarshalJSON(data []byte) error { return unmarshalStruct(data, v) }

func (v *ValidatorPreregistrationV022) MarshalJSON() ([]byte, error) { return marshalStruct(v) }
func (v *ValidatorPreregistrationV022) UnmarshalJSON(data []byte) error {
	return unmarshalStruct(data, v)
}

func (v *BuilderPreregistrationV022) MarshalJSON() ([]byte, error) { return marshalStruct(v) }
func (v *BuilderPreregistrationV022) UnmarshalJSON(data []byte) error {
	return unmarshalStruct(data, v)
}

func (v *AttestationV022) MarshalJSON() ([]byte, error)    { return marshalStruct(v) }
func (v *AttestationV022) UnmarshalJSON(data []byte) error { return unmarshalStruct(data, v) }

func (v *AggregateAndProofV022) MarshalJSON() ([]byte, error)    { return marshalStruct(v) }
func (v *AggregateAndProofV022) UnmarshalJSON(data []byte) error { return unmarshalStruct(data, v) }

func (v *SignedAggregateAndProofV022) MarshalJSON() ([]byte, error) { return marshalStruct(v) }
func (v *SignedAggregateAndProofV022) UnmarshalJSON(data []byte) error {
	return unmarshalStruct(data, v)
}

func (v *SingleAttestationV022) MarshalJSON() ([]byte, error)    { return marshalStruct(v) }
func (v *SingleAttestationV022) UnmarshalJSON(data []byte) error { return unmarshalStruct(data, v) }

func (v *PayloadAttestationMessageV022) MarshalJSON() ([]byte, error) { return marshalStruct(v) }
func (v *PayloadAttestationMessageV022) UnmarshalJSON(data []byte) error {
	return unmarshalStruct(data, v)
}

func (v *SignedExecutionPayloadBidV022) MarshalJSON() ([]byte, error) { return marshalStruct(v) }
func (v *SignedExecutionPayloadBidV022) UnmarshalJSON(data []byte) error {
	return unmarshalStruct(data, v)
}

func (v *BeaconBlockBodyV022) MarshalJSON() ([]byte, error)    { return marshalStruct(v) }
func (v *BeaconBlockBodyV022) UnmarshalJSON(data []byte) error { return unmarshalStruct(data, v) }

func (v *BeaconBlockV022) MarshalJSON() ([]byte, error)    { return marshalStruct(v) }
func (v *BeaconBlockV022) UnmarshalJSON(data []byte) error { return unmarshalStruct(data, v) }

func (v *SignedBeaconBlockV022) MarshalJSON() ([]byte, error)    { return marshalStruct(v) }
func (v *SignedBeaconBlockV022) UnmarshalJSON(data []byte) error { return unmarshalStruct(data, v) }

func (v *SignedExecutionPayloadEnvelopeV022) MarshalJSON() ([]byte, error) { return marshalStruct(v) }
func (v *SignedExecutionPayloadEnvelopeV022) UnmarshalJSON(data []byte) error {
	return unmarshalStruct(data, v)
}

func (v *BeaconStateV022) MarshalJSON() ([]byte, error)    { return marshalStruct(v) }
func (v *BeaconStateV022) UnmarshalJSON(data []byte) error { return unmarshalStruct(data, v) }

func (v *ExecutionPayloadEnvelopeV022) MarshalJSON() ([]byte, error) { return marshalStruct(v) }
func (v *ExecutionPayloadEnvelopeV022) UnmarshalJSON(data []byte) error {
	return unmarshalStruct(data, v)
}

func (v *SignedExecutionPayloadEnvelopePrivateV022) MarshalJSON() ([]byte, error) {
	return marshalStruct(v)
}
func (v *SignedExecutionPayloadEnvelopePrivateV022) UnmarshalJSON(data []byte) error {
	return unmarshalStruct(data, v)
}

func LegacyProposerSlashingsV022(slashings []*ProposerSlashingV022) []*phase0.ProposerSlashing {
	legacy := make([]*phase0.ProposerSlashing, len(slashings))
	for i, p := range slashings {
		if p == nil {
			continue
		}
		legacy[i] = &phase0.ProposerSlashing{}
		if p.SignedHeader1 != nil {
			legacy[i].SignedHeader1 = &phase0.SignedBeaconBlockHeader{Message: p.SignedHeader1.Message}
		}
		if p.SignedHeader2 != nil {
			legacy[i].SignedHeader2 = &phase0.SignedBeaconBlockHeader{Message: p.SignedHeader2.Message}
		}
	}
	return legacy
}
