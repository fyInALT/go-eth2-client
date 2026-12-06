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

package pq

import (
	bitfield "github.com/OffchainLabs/go-bitfield"
	"github.com/ethpandaops/go-eth2-client/spec/altair"
	"github.com/ethpandaops/go-eth2-client/spec/bellatrix"
	"github.com/ethpandaops/go-eth2-client/spec/capella"
	"github.com/ethpandaops/go-eth2-client/spec/electra"
	"github.com/ethpandaops/go-eth2-client/spec/gloas"
	"github.com/ethpandaops/go-eth2-client/spec/phase0"
	"github.com/holiman/uint256"
)

type ValidatorPQRegistrationRequest struct {
	SourceAddress   bellatrix.ExecutionAddress `json:"source_address" ssz-size:"20"`
	ValidatorPubkey phase0.BLSPubKey           `json:"validator_pubkey" ssz-size:"48"`
	PQData          [64]byte                   `json:"pq_data" ssz-size:"64"`
}

type BuilderPQRegistrationRequest struct {
	SourceAddress bellatrix.ExecutionAddress `json:"source_address" ssz-size:"20"`
	BuilderPubkey phase0.BLSPubKey           `json:"builder_pubkey" ssz-size:"48"`
	PQData        [32]byte                   `json:"pq_data" ssz-size:"32"`
}

type ExecutionRequestsCurrent struct {
	Deposits                  []*electra.DepositRequest          `ssz-index:"0" json:"deposits" ssz-type:"progressive-list"`
	Withdrawals               []*electra.WithdrawalRequest       `ssz-index:"1" json:"withdrawals" ssz-type:"progressive-list"`
	Consolidations            []*electra.ConsolidationRequest    `ssz-index:"2" json:"consolidations" ssz-type:"progressive-list"`
	BuilderDeposits           []*gloas.BuilderDepositRequest     `ssz-index:"3" json:"builder_deposits" ssz-type:"progressive-list"`
	BuilderExits              []*gloas.BuilderExitRequest        `ssz-index:"4" json:"builder_exits" ssz-type:"progressive-list"`
	ValidatorPQRegistrations  []*ValidatorPQRegistrationRequest  `ssz-index:"5" json:"validator_pq_registrations" ssz-type:"progressive-list"`
	BuilderPQRegistrations    []*BuilderPQRegistrationRequest    `ssz-index:"6" json:"builder_pq_registrations" ssz-type:"progressive-list"`
	ValidatorPreregistrations []*ValidatorPreregistrationRequest `ssz-index:"7" json:"validator_preregistrations" ssz-type:"progressive-list"`
	BuilderPreregistrations   []*BuilderPreregistrationRequest   `ssz-index:"8" json:"builder_preregistrations" ssz-type:"progressive-list"`
	VoluntaryExits            []*VoluntaryExitRequest            `ssz-index:"9" json:"voluntary_exits" ssz-type:"progressive-list"`
}

type IndexedAttestationCurrent struct {
	AttestingIndices []uint64                `ssz-index:"0" json:"attesting_indices" ssz-type:"progressive-list"`
	Data             *phase0.AttestationData `ssz-index:"1" json:"data"`
	Proof            []byte                  `ssz-index:"3" dynssz-max:"MAX_STARK_PROOF_SIZE" json:"proof" ssz-max:"1048576"`
}

type AttesterSlashingCurrent struct {
	Attestation1 *IndexedAttestationCurrent `json:"attestation_1"`
	Attestation2 *IndexedAttestationCurrent `json:"attestation_2"`
}

type ExecutionPayloadEnvelopeCurrent struct {
	Payload               *ExecutionPayloadCurrent  `ssz-index:"0" json:"payload"`
	ExecutionRequests     *ExecutionRequestsCurrent `ssz-index:"1" json:"execution_requests"`
	BuilderIndex          gloas.BuilderIndex        `ssz-index:"2" json:"builder_index"`
	BeaconBlockRoot       phase0.Root               `ssz-index:"3" json:"beacon_block_root"`
	ParentBeaconBlockRoot phase0.Root               `ssz-index:"4" json:"parent_beacon_block_root"`
}

type SignedExecutionPayloadEnvelopeCurrent struct {
	Message       *ExecutionPayloadEnvelopeCurrent `json:"message"`
	XMSSSignature XMSSSignature                    `json:"signature" ssz-size:"2404"`
}

type BeaconBlockBodyCurrent struct {
	VRFReveal                 VRFProof                   `ssz-index:"0" json:"randao_reveal" ssz-size:"32,32"`
	Graffiti                  [32]byte                   `ssz-index:"2" json:"graffiti"`
	XMSSProposerSlashings     []*ProposerSlashing        `ssz-index:"3" json:"proposer_slashings" ssz-type:"progressive-list"`
	AttesterSlashings         []*AttesterSlashingCurrent `ssz-index:"4" json:"attester_slashings" ssz-type:"progressive-list"`
	Attestations              []*Attestation             `ssz-index:"5" json:"attestations" ssz-type:"progressive-list"`
	SignedExecutionPayloadBid *SignedExecutionPayloadBid `ssz-index:"10" json:"signed_execution_payload_bid"`
	ParentExecutionRequests   *ExecutionRequestsCurrent  `ssz-index:"12" json:"parent_execution_requests"`
	AttestationProof          []byte                     `ssz-index:"13" dynssz-max:"MAX_STARK_PROOF_SIZE" json:"proof" ssz-max:"1048576"`
}

type BeaconBlockCurrent struct {
	Slot          phase0.Slot             `json:"slot"`
	ProposerIndex phase0.ValidatorIndex   `json:"proposer_index"`
	ParentRoot    phase0.Root             `json:"parent_root" ssz-size:"32"`
	StateRoot     phase0.Root             `json:"state_root" ssz-size:"32"`
	Body          *BeaconBlockBodyCurrent `json:"body"`
}

type SignedBeaconBlockCurrent struct {
	Message       *BeaconBlockCurrent `json:"message"`
	XMSSSignature XMSSSignature       `json:"signature" ssz-size:"2404"`
}

type BeaconStateCurrent struct {
	GenesisTime                   uint64                              `ssz-index:"0" json:"genesis_time"`
	GenesisValidatorsRoot         phase0.Root                         `ssz-index:"1" json:"genesis_validators_root" ssz-size:"32"`
	Slot                          phase0.Slot                         `ssz-index:"2" json:"slot"`
	Fork                          *phase0.Fork                        `ssz-index:"3" json:"fork"`
	LatestBlockHeader             *phase0.BeaconBlockHeader           `ssz-index:"4" json:"latest_block_header"`
	BlockRoots                    []phase0.Root                       `ssz-index:"5" dynssz-size:"SLOTS_PER_HISTORICAL_ROOT,32" json:"block_roots" ssz-size:"8192,32"`
	StateRoots                    []phase0.Root                       `ssz-index:"6" dynssz-size:"SLOTS_PER_HISTORICAL_ROOT,32" json:"state_roots" ssz-size:"8192,32"`
	HistoricalRoots               []phase0.Root                       `ssz-index:"7" json:"historical_roots" ssz-max:"16777216" ssz-size:"?,32"`
	XMSSValidators                []*Validator                        `ssz-index:"11" json:"validators" ssz-type:"progressive-list"`
	Balances                      []phase0.Gwei                       `ssz-index:"12" json:"balances" ssz-type:"progressive-list"`
	RANDAOMixes                   []phase0.Root                       `ssz-index:"13" dynssz-size:"EPOCHS_PER_HISTORICAL_VECTOR,32" json:"randao_mixes" ssz-size:"65536,32"`
	Slashings                     []phase0.Gwei                       `ssz-index:"14" dynssz-size:"EPOCHS_PER_SLASHINGS_VECTOR" json:"slashings" ssz-size:"8192"`
	PreviousEpochParticipation    []altair.ParticipationFlags         `ssz-index:"15" json:"previous_epoch_participation" ssz-type:"progressive-list"`
	CurrentEpochParticipation     []altair.ParticipationFlags         `ssz-index:"16" json:"current_epoch_participation" ssz-type:"progressive-list"`
	JustificationBits             bitfield.Bitvector4                 `ssz-index:"17" json:"justification_bits" ssz-size:"1"`
	PreviousJustifiedCheckpoint   *phase0.Checkpoint                  `ssz-index:"18" json:"previous_justified_checkpoint"`
	CurrentJustifiedCheckpoint    *phase0.Checkpoint                  `ssz-index:"19" json:"current_justified_checkpoint"`
	FinalizedCheckpoint           *phase0.Checkpoint                  `ssz-index:"20" json:"finalized_checkpoint"`
	InactivityScores              []uint64                            `ssz-index:"21" json:"inactivity_scores" ssz-type:"progressive-list"`
	LatestBlockHash               phase0.Hash32                       `ssz-index:"24" json:"latest_block_hash" ssz-size:"32"`
	NextWithdrawalIndex           capella.WithdrawalIndex             `ssz-index:"25" json:"next_withdrawal_index"`
	NextWithdrawalValidatorIndex  phase0.ValidatorIndex               `ssz-index:"26" json:"next_withdrawal_validator_index"`
	HistoricalSummaries           []*capella.HistoricalSummary        `ssz-index:"27" json:"historical_summaries" ssz-max:"16777216"`
	DepositBalanceToConsume       phase0.Gwei                         `ssz-index:"29" json:"deposit_balance_to_consume"`
	ExitBalanceToConsume          phase0.Gwei                         `ssz-index:"30" json:"exit_balance_to_consume"`
	EarliestExitEpoch             phase0.Epoch                        `ssz-index:"31" json:"earliest_exit_epoch"`
	ConsolidationBalanceToConsume phase0.Gwei                         `ssz-index:"32" json:"consolidation_balance_to_consume"`
	EarliestConsolidationEpoch    phase0.Epoch                        `ssz-index:"33" json:"earliest_consolidation_epoch"`
	PendingDeposits               []*electra.PendingDeposit           `ssz-index:"34" json:"pending_deposits" ssz-type:"progressive-list"`
	PendingPartialWithdrawals     []*electra.PendingPartialWithdrawal `ssz-index:"35" json:"pending_partial_withdrawals" ssz-type:"progressive-list"`
	PendingConsolidations         []*electra.PendingConsolidation     `ssz-index:"36" json:"pending_consolidations" ssz-type:"progressive-list"`
	ProposerLookahead             []phase0.ValidatorIndex             `ssz-index:"37" dynssz-size:"(MIN_SEED_LOOKAHEAD+1)*SLOTS_PER_EPOCH" json:"proposer_lookahead" ssz-size:"64"`
	XMSSBuilders                  []*Builder                          `ssz-index:"38" json:"builders" ssz-type:"progressive-list"`
	NextWithdrawalBuilderIndex    gloas.BuilderIndex                  `ssz-index:"39" json:"next_withdrawal_builder_index"`
	ExecutionPayloadAvailability  []uint8                             `ssz-index:"40" dynssz-size:"SLOTS_PER_HISTORICAL_ROOT/8" json:"execution_payload_availability" ssz-size:"1024"`
	BuilderPendingPayments        []*gloas.BuilderPendingPayment      `ssz-index:"41" dynssz-size:"SLOTS_PER_EPOCH*2" json:"builder_pending_payments" ssz-size:"64"`
	BuilderPendingWithdrawals     []*gloas.BuilderPendingWithdrawal   `ssz-index:"42" json:"builder_pending_withdrawals" ssz-type:"progressive-list"`
	LatestExecutionPayloadBid     *gloas.ExecutionPayloadBid          `ssz-index:"43" json:"latest_execution_payload_bid"`
	PayloadExpectedWithdrawals    []*capella.Withdrawal               `ssz-index:"44" json:"payload_expected_withdrawals" ssz-type:"progressive-list"`
	PTCWindow                     [][]phase0.ValidatorIndex           `ssz-index:"45" dynssz-size:"(2+MIN_SEED_LOOKAHEAD)*SLOTS_PER_EPOCH,PTC_SIZE" json:"ptc_window" ssz-size:"96,512"`
	ValidatorPreregistrations     []*ValidatorPreregistration         `ssz-index:"48" json:"validator_preregistrations" ssz-type:"progressive-list"`
	BuilderPreregistrations       []*BuilderPreregistration           `ssz-index:"49" json:"builder_preregistrations" ssz-type:"progressive-list"`
	AggregationCommitteeWindow    [][][]phase0.ValidatorIndex         `ssz-index:"50" dynssz-size:"(2+MIN_SEED_LOOKAHEAD)*SLOTS_PER_EPOCH" json:"aggregation_committee_window" ssz-size:"96" ssz-type:"vector,progressive-list,progressive-list"` //nolint:revive
}

func (v *ExecutionRequestsCurrent) MarshalJSON() ([]byte, error)    { return marshalStruct(v) }
func (v *ExecutionRequestsCurrent) UnmarshalJSON(data []byte) error { return unmarshalStruct(data, v) }

func (v *IndexedAttestationCurrent) MarshalJSON() ([]byte, error)    { return marshalStruct(v) }
func (v *IndexedAttestationCurrent) UnmarshalJSON(data []byte) error { return unmarshalStruct(data, v) }

func (v *AttesterSlashingCurrent) MarshalJSON() ([]byte, error)    { return marshalStruct(v) }
func (v *AttesterSlashingCurrent) UnmarshalJSON(data []byte) error { return unmarshalStruct(data, v) }

func (v *ExecutionPayloadEnvelopeCurrent) MarshalJSON() ([]byte, error) { return marshalStruct(v) }
func (v *ExecutionPayloadEnvelopeCurrent) UnmarshalJSON(data []byte) error {
	return unmarshalStruct(data, v)
}

func (v *SignedExecutionPayloadEnvelopeCurrent) MarshalJSON() ([]byte, error) {
	return marshalStruct(v)
}

func (v *SignedExecutionPayloadEnvelopeCurrent) UnmarshalJSON(data []byte) error {
	return unmarshalStruct(data, v)
}

func (v *BeaconBlockBodyCurrent) MarshalJSON() ([]byte, error)    { return marshalStruct(v) }
func (v *BeaconBlockBodyCurrent) UnmarshalJSON(data []byte) error { return unmarshalStruct(data, v) }

func (v *BeaconBlockCurrent) MarshalJSON() ([]byte, error)    { return marshalStruct(v) }
func (v *BeaconBlockCurrent) UnmarshalJSON(data []byte) error { return unmarshalStruct(data, v) }

func (v *SignedBeaconBlockCurrent) MarshalJSON() ([]byte, error)    { return marshalStruct(v) }
func (v *SignedBeaconBlockCurrent) UnmarshalJSON(data []byte) error { return unmarshalStruct(data, v) }

func (v *BeaconStateCurrent) MarshalJSON() ([]byte, error)    { return marshalStruct(v) }
func (v *BeaconStateCurrent) UnmarshalJSON(data []byte) error { return unmarshalStruct(data, v) }

func (v *ValidatorPQRegistrationRequest) MarshalJSON() ([]byte, error) { return marshalStruct(v) }
func (v *ValidatorPQRegistrationRequest) UnmarshalJSON(data []byte) error {
	return unmarshalStruct(data, v)
}

func (v *BuilderPQRegistrationRequest) MarshalJSON() ([]byte, error) { return marshalStruct(v) }
func (v *BuilderPQRegistrationRequest) UnmarshalJSON(data []byte) error {
	return unmarshalStruct(data, v)
}

type ExecutionPayloadCurrent struct {
	ParentHash      phase0.Hash32              `ssz-index:"0" json:"parent_hash"`
	FeeRecipient    bellatrix.ExecutionAddress `ssz-index:"1" json:"fee_recipient"`
	StateRoot       phase0.Root                `ssz-index:"2" json:"state_root"`
	ReceiptsRoot    phase0.Root                `ssz-index:"3" json:"receipts_root"`
	LogsBloom       [256]byte                  `ssz-index:"4" json:"logs_bloom"`
	PrevRandao      [32]byte                   `ssz-index:"5" json:"prev_randao"`
	BlockNumber     uint64                     `ssz-index:"6" json:"block_number"`
	GasLimit        uint64                     `ssz-index:"7" json:"gas_limit"`
	GasUsed         uint64                     `ssz-index:"8" json:"gas_used"`
	Timestamp       uint64                     `ssz-index:"9" json:"timestamp"`
	ExtraData       []byte                     `ssz-index:"10" dynssz-max:"MAX_EXTRA_DATA_BYTES" json:"extra_data" ssz-max:"32"`
	BaseFeePerGas   *uint256.Int               `ssz-index:"11" json:"base_fee_per_gas" ssz-type:"uint256"`
	BlockHash       phase0.Hash32              `ssz-index:"12" json:"block_hash"`
	Transactions    []bellatrix.Transaction    `ssz-index:"13" json:"transactions" ssz-type:"progressive-list,progressive-list"`
	Withdrawals     []*capella.Withdrawal      `ssz-index:"14" json:"withdrawals" ssz-type:"progressive-list"`
	BlobGasUsed     uint64                     `ssz-index:"15" json:"blob_gas_used"`
	ExcessBlobGas   uint64                     `ssz-index:"16" json:"excess_blob_gas"`
	BlockAccessList gloas.BlockAccessList      `ssz-index:"17" json:"block_access_list" ssz-type:"progressive-list"`
	SlotNumber      uint64                     `ssz-index:"18" json:"slot_number"`
	DependencyProof []byte                     `ssz-index:"19" json:"dependency_proof" ssz-max:"1048576"`
}

func (v *ExecutionPayloadCurrent) MarshalJSON() ([]byte, error)    { return marshalStruct(v) }
func (v *ExecutionPayloadCurrent) UnmarshalJSON(data []byte) error { return unmarshalStruct(data, v) }
