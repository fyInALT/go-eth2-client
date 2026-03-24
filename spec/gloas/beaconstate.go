// Copyright © 2025 Attestant Limited.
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

package gloas

import (
	"fmt"

	bitfield "github.com/OffchainLabs/go-bitfield"
	"github.com/attestantio/go-eth2-client/spec/altair"
	"github.com/attestantio/go-eth2-client/spec/capella"
	"github.com/attestantio/go-eth2-client/spec/electra"
	"github.com/attestantio/go-eth2-client/spec/phase0"
	"github.com/goccy/go-yaml"
)

// BeaconState represents a Gloas beacon state.
// Field order MUST match Lighthouse's BeaconStateGloas in consensus/types/src/state/beacon_state.rs
// IMPORTANT: Gloas does NOT have latest_execution_payload_header field!
// Instead, it has latest_execution_payload_bid.
//
//nolint:revive
type BeaconState struct {
	GenesisTime                   uint64
	GenesisValidatorsRoot         phase0.Root `ssz-size:"32"`
	Slot                          phase0.Slot
	Fork                          *phase0.Fork
	LatestBlockHeader             *phase0.BeaconBlockHeader
	BlockRoots                    []phase0.Root `dynssz-size:"SLOTS_PER_HISTORICAL_ROOT,32" ssz-size:"8192,32"`
	StateRoots                    []phase0.Root `dynssz-size:"SLOTS_PER_HISTORICAL_ROOT,32" ssz-size:"8192,32"`
	HistoricalRoots               []phase0.Root `dynssz-max:"HISTORICAL_ROOTS_LIMIT" ssz-max:"16777216" ssz-size:"?,32"`
	ETH1Data                      *phase0.ETH1Data
	ETH1DataVotes                 []*phase0.ETH1Data `dynssz-max:"EPOCHS_PER_ETH1_VOTING_PERIOD*SLOTS_PER_EPOCH" ssz-max:"2048"`
	ETH1DepositIndex              uint64
	Validators                    []*phase0.Validator         `dynssz-max:"VALIDATOR_REGISTRY_LIMIT" ssz-max:"1099511627776"`
	Balances                      []phase0.Gwei               `dynssz-max:"VALIDATOR_REGISTRY_LIMIT" ssz-max:"1099511627776"`
	RANDAOMixes                   []phase0.Root               `dynssz-size:"EPOCHS_PER_HISTORICAL_VECTOR,32" ssz-size:"65536,32"`
	Slashings                     []phase0.Gwei               `dynssz-size:"EPOCHS_PER_SLASHINGS_VECTOR" ssz-size:"8192"`
	PreviousEpochParticipation    []altair.ParticipationFlags `dynssz-max:"VALIDATOR_REGISTRY_LIMIT" ssz-max:"1099511627776"`
	CurrentEpochParticipation     []altair.ParticipationFlags `dynssz-max:"VALIDATOR_REGISTRY_LIMIT" ssz-max:"1099511627776"`
	JustificationBits             bitfield.Bitvector4         `ssz-size:"1"`
	PreviousJustifiedCheckpoint   *phase0.Checkpoint
	CurrentJustifiedCheckpoint    *phase0.Checkpoint
	FinalizedCheckpoint           *phase0.Checkpoint
	InactivityScores              []uint64 `dynssz-max:"VALIDATOR_REGISTRY_LIMIT" ssz-max:"1099511627776"`
	CurrentSyncCommittee          *altair.SyncCommittee
	NextSyncCommittee             *altair.SyncCommittee
	// NOTE: Gloas does NOT have latest_execution_payload_header!
	// It only has latest_execution_payload_bid.
	LatestExecutionPayloadBid     *ExecutionPayloadBid
	NextWithdrawalIndex           capella.WithdrawalIndex
	NextWithdrawalValidatorIndex  phase0.ValidatorIndex
	HistoricalSummaries           []*capella.HistoricalSummary `dynssz-max:"HISTORICAL_ROOTS_LIMIT" ssz-max:"16777216"`
	DepositRequestsStartIndex     uint64
	DepositBalanceToConsume       phase0.Gwei
	ExitBalanceToConsume          phase0.Gwei
	EarliestExitEpoch             phase0.Epoch
	ConsolidationBalanceToConsume phase0.Gwei
	EarliestConsolidationEpoch    phase0.Epoch
	PendingDeposits               []*electra.PendingDeposit           `dynssz-max:"PENDING_DEPOSITS_LIMIT" ssz-max:"134217728"`
	PendingPartialWithdrawals     []*electra.PendingPartialWithdrawal `dynssz-max:"PENDING_PARTIAL_WITHDRAWALS_LIMIT" ssz-max:"134217728"`
	PendingConsolidations         []*electra.PendingConsolidation     `dynssz-max:"PENDING_CONSOLIDATIONS_LIMIT" ssz-max:"262144"`
	ProposerLookahead             []uint64                           `dynssz-size:"(MIN_SEED_LOOKAHEAD+1)*SLOTS_PER_EPOCH" ssz-size:"64"`
	// Gloas-specific fields
	Builders                      []Builder                          `dynssz-max:"BUILDER_REGISTRY_LIMIT" ssz-max:"1099511627776"`
	NextWithdrawalBuilderIndex    uint64
	ExecutionPayloadAvailability  [1024]byte                        `ssz-size:"1024"` // BitVector[SLOTS_PER_HISTORICAL_ROOT] = 8192 bits = 1024 bytes
	BuilderPendingPayments        []BuilderPendingPayment           `dynssz-size:"BUILDER_PENDING_PAYMENTS_LIMIT" ssz-size:"64"` // Vector (fixed-size), not List
	BuilderPendingWithdrawals     []BuilderPendingWithdrawal        `dynssz-max:"BUILDER_PENDING_WITHDRAWALS_LIMIT" ssz-max:"262144"`
	LatestBlockHash               phase0.Root                       `ssz-size:"32"`
	PayloadExpectedWithdrawals    []capella.Withdrawal              `dynssz-max:"MAX_WITHDRAWALS_PER_PAYLOAD" ssz-max:"16"`
}

// BeaconStateHeze represents a Heze beacon state.
// The only difference from Gloas is that LatestExecutionPayloadBid uses ExecutionPayloadBidHeze
// which has an additional InclusionListBits field.
// Field order MUST match Lighthouse's BeaconStateHeze.
// IMPORTANT: Heze does NOT have latest_execution_payload_header field!
//
//nolint:revive
type BeaconStateHeze struct {
	GenesisTime                   uint64
	GenesisValidatorsRoot         phase0.Root `ssz-size:"32"`
	Slot                          phase0.Slot
	Fork                          *phase0.Fork
	LatestBlockHeader             *phase0.BeaconBlockHeader
	BlockRoots                    []phase0.Root `dynssz-size:"SLOTS_PER_HISTORICAL_ROOT,32" ssz-size:"8192,32"`
	StateRoots                    []phase0.Root `dynssz-size:"SLOTS_PER_HISTORICAL_ROOT,32" ssz-size:"8192,32"`
	HistoricalRoots               []phase0.Root `dynssz-max:"HISTORICAL_ROOTS_LIMIT" ssz-max:"16777216" ssz-size:"?,32"`
	ETH1Data                      *phase0.ETH1Data
	ETH1DataVotes                 []*phase0.ETH1Data `dynssz-max:"EPOCHS_PER_ETH1_VOTING_PERIOD*SLOTS_PER_EPOCH" ssz-max:"2048"`
	ETH1DepositIndex              uint64
	Validators                    []*phase0.Validator         `dynssz-max:"VALIDATOR_REGISTRY_LIMIT" ssz-max:"1099511627776"`
	Balances                      []phase0.Gwei               `dynssz-max:"VALIDATOR_REGISTRY_LIMIT" ssz-max:"1099511627776"`
	RANDAOMixes                   []phase0.Root               `dynssz-size:"EPOCHS_PER_HISTORICAL_VECTOR,32" ssz-size:"65536,32"`
	Slashings                     []phase0.Gwei               `dynssz-size:"EPOCHS_PER_SLASHINGS_VECTOR" ssz-size:"8192"`
	PreviousEpochParticipation    []altair.ParticipationFlags `dynssz-max:"VALIDATOR_REGISTRY_LIMIT" ssz-max:"1099511627776"`
	CurrentEpochParticipation     []altair.ParticipationFlags `dynssz-max:"VALIDATOR_REGISTRY_LIMIT" ssz-max:"1099511627776"`
	JustificationBits             bitfield.Bitvector4         `ssz-size:"1"`
	PreviousJustifiedCheckpoint   *phase0.Checkpoint
	CurrentJustifiedCheckpoint    *phase0.Checkpoint
	FinalizedCheckpoint           *phase0.Checkpoint
	InactivityScores              []uint64 `dynssz-max:"VALIDATOR_REGISTRY_LIMIT" ssz-max:"1099511627776"`
	CurrentSyncCommittee          *altair.SyncCommittee
	NextSyncCommittee             *altair.SyncCommittee
	// NOTE: Heze does NOT have latest_execution_payload_header!
	// It only has latest_execution_payload_bid (with InclusionListBits).
	LatestExecutionPayloadBid     *ExecutionPayloadBidHeze
	NextWithdrawalIndex           capella.WithdrawalIndex
	NextWithdrawalValidatorIndex  phase0.ValidatorIndex
	HistoricalSummaries           []*capella.HistoricalSummary `dynssz-max:"HISTORICAL_ROOTS_LIMIT" ssz-max:"16777216"`
	DepositRequestsStartIndex     uint64
	DepositBalanceToConsume       phase0.Gwei
	ExitBalanceToConsume          phase0.Gwei
	EarliestExitEpoch             phase0.Epoch
	ConsolidationBalanceToConsume phase0.Gwei
	EarliestConsolidationEpoch    phase0.Epoch
	PendingDeposits               []*electra.PendingDeposit           `dynssz-max:"PENDING_DEPOSITS_LIMIT" ssz-max:"134217728"`
	PendingPartialWithdrawals     []*electra.PendingPartialWithdrawal `dynssz-max:"PENDING_PARTIAL_WITHDRAWALS_LIMIT" ssz-max:"134217728"`
	PendingConsolidations         []*electra.PendingConsolidation     `dynssz-max:"PENDING_CONSOLIDATIONS_LIMIT" ssz-max:"262144"`
	ProposerLookahead             []uint64                           `dynssz-size:"(MIN_SEED_LOOKAHEAD+1)*SLOTS_PER_EPOCH" ssz-size:"64"`
	// Gloas/Heze-specific fields
	Builders                      []Builder                          `dynssz-max:"BUILDER_REGISTRY_LIMIT" ssz-max:"1099511627776"`
	NextWithdrawalBuilderIndex    uint64
	ExecutionPayloadAvailability  [1024]byte                        `ssz-size:"1024"` // BitVector[SLOTS_PER_HISTORICAL_ROOT] = 8192 bits = 1024 bytes
	BuilderPendingPayments        []BuilderPendingPayment           `dynssz-size:"BUILDER_PENDING_PAYMENTS_LIMIT" ssz-size:"64"` // Vector (fixed-size), not List
	BuilderPendingWithdrawals     []BuilderPendingWithdrawal        `dynssz-max:"BUILDER_PENDING_WITHDRAWALS_LIMIT" ssz-max:"262144"`
	LatestBlockHash               phase0.Root                       `ssz-size:"32"`
	PayloadExpectedWithdrawals    []capella.Withdrawal              `dynssz-max:"MAX_WITHDRAWALS_PER_PAYLOAD" ssz-max:"16"`
}

// Builder represents a builder in the builder registry.
// Matches Lighthouse's Builder struct in consensus/types/src/builder/builder.rs
type Builder struct {
	Pubkey            phase0.BLSPubKey `ssz-size:"48"` // 48-byte BLS public key
	Version           uint8
	ExecutionAddress  [20]byte `ssz-size:"20"` // 20-byte address (must be fixed array for SSZ)
	Balance           uint64
	DepositEpoch      phase0.Epoch
	WithdrawableEpoch phase0.Epoch
}

// BuilderPendingPayment represents a pending payment to a builder.
// Matches Lighthouse's BuilderPendingPayment struct
// Note: Withdrawal is a value type (not pointer) to match Lighthouse's SSZ encoding
type BuilderPendingPayment struct {
	Weight     uint64
	Withdrawal BuilderPendingWithdrawal
}

// BuilderPendingWithdrawal represents a pending withdrawal from a builder.
// Matches Lighthouse's BuilderPendingWithdrawal struct
type BuilderPendingWithdrawal struct {
	FeeRecipient  [20]byte `ssz-size:"20"` // 20-byte address (must be fixed array for SSZ)
	Amount        uint64
	BuilderIndex  uint64
}

// String returns a string version of the structure.
func (b *BeaconState) String() string {
	data, err := yaml.Marshal(b)
	if err != nil {
		return fmt.Sprintf("ERR: %v", err)
	}
	return string(data)
}

// String returns a string version of the structure.
func (b *BeaconStateHeze) String() string {
	data, err := yaml.Marshal(b)
	if err != nil {
		return fmt.Sprintf("ERR: %v", err)
	}
	return string(data)
}