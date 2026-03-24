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
	"github.com/attestantio/go-eth2-client/spec/deneb"
	"github.com/attestantio/go-eth2-client/spec/phase0"
)

// ExecutionPayloadBid represents an execution payload bid from a builder for Gloas fork.
// This is used in Gloas (EIP-7732 ePBS) fork. Heze uses ExecutionPayloadBidHeze which has
// additional InclusionListBits field.
type ExecutionPayloadBid struct {
	ParentBlockHash   phase0.Hash32         `json:"parent_block_hash" ssz-size:"32"`
	ParentBlockRoot   phase0.Root           `json:"parent_block_root" ssz-size:"32"`
	BlockHash         phase0.Hash32         `json:"block_hash" ssz-size:"32"`
	PrevRandao        phase0.Hash32         `json:"prev_randao" ssz-size:"32"`
	FeeRecipient      [20]byte              `json:"fee_recipient" ssz-size:"20"`
	GasLimit          uint64                `json:"gas_limit"`
	BuilderIndex      uint64                `json:"builder_index"`
	Slot              phase0.Slot           `json:"slot"`
	Value             uint64                `json:"value"`
	ExecutionPayment  uint64                `json:"execution_payment"`
	BlobKZGCommitments []deneb.KZGCommitment `json:"blob_kzg_commitments" dynssz-max:"MAX_BLOB_COMMITMENTS_PER_BLOCK" ssz-max:"4096" ssz-size:"?,48"`
}

// ExecutionPayloadBidHeze represents an execution payload bid from a builder for Heze fork.
// This extends the Gloas ExecutionPayloadBid with InclusionListBits (EIP-7805 FOCIL).
type ExecutionPayloadBidHeze struct {
	ParentBlockHash   phase0.Hash32         `json:"parent_block_hash" ssz-size:"32"`
	ParentBlockRoot   phase0.Root           `json:"parent_block_root" ssz-size:"32"`
	BlockHash         phase0.Hash32         `json:"block_hash" ssz-size:"32"`
	PrevRandao        phase0.Hash32         `json:"prev_randao" ssz-size:"32"`
	FeeRecipient      [20]byte              `json:"fee_recipient" ssz-size:"20"`
	GasLimit          uint64                `json:"gas_limit"`
	BuilderIndex      uint64                `json:"builder_index"`
	Slot              phase0.Slot           `json:"slot"`
	Value             uint64                `json:"value"`
	ExecutionPayment  uint64                `json:"execution_payment"`
	BlobKZGCommitments []deneb.KZGCommitment `json:"blob_kzg_commitments" dynssz-max:"MAX_BLOB_COMMITMENTS_PER_BLOCK" ssz-max:"4096" ssz-size:"?,48"`
	// InclusionListBits is a BitVector[16] indicating which IL committee members' ILs are satisfied
	InclusionListBits [2]byte               `json:"inclusion_list_bits" ssz-size:"2"`
}

// SignedExecutionPayloadBid represents a signed execution payload bid for Gloas.
// The JSON tag "message_gloas" matches the Lighthouse API response format.
type SignedExecutionPayloadBid struct {
	Message   *ExecutionPayloadBid    `json:"message_gloas"`
	Signature phase0.BLSSignature     `json:"signature" ssz-size:"96"`
}

// SignedExecutionPayloadBidHeze represents a signed execution payload bid for Heze.
// The JSON tag "message_heze" matches the Lighthouse API response format.
type SignedExecutionPayloadBidHeze struct {
	Message   *ExecutionPayloadBidHeze `json:"message_heze"`
	Signature phase0.BLSSignature      `json:"signature" ssz-size:"96"`
}

// GetInclusionListBits returns the InclusionListBits as a parsed structure.
func (b *ExecutionPayloadBidHeze) GetInclusionListBits() InclusionListBits {
	return InclusionListBits(b.InclusionListBits)
}

// SatisfiedILCount returns the count of satisfied ILs based on InclusionListBits.
func (b *ExecutionPayloadBidHeze) SatisfiedILCount() int {
	return b.GetInclusionListBits().SetCount()
}

// IsILSatisfied returns true if the IL at the given committee index was satisfied.
func (b *ExecutionPayloadBidHeze) IsILSatisfied(committeeIndex int) bool {
	return b.GetInclusionListBits().IsSet(committeeIndex)
}