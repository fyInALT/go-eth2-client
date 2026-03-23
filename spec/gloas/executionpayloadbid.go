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
	ParentBlockHash   phase0.Hash32         `ssz-size:"32"`
	ParentBlockRoot   phase0.Root           `ssz-size:"32"`
	BlockHash         phase0.Hash32         `ssz-size:"32"`
	PrevRandao        phase0.Hash32         `ssz-size:"32"`
	FeeRecipient      [20]byte              `ssz-size:"20"`
	GasLimit          uint64
	BuilderIndex      uint64
	Slot              phase0.Slot
	Value             uint64
	ExecutionPayment  uint64
	BlobKZGCommitments []deneb.KZGCommitment `dynssz-max:"MAX_BLOB_COMMITMENTS_PER_BLOCK" ssz-max:"4096" ssz-size:"?,48"`
}

// ExecutionPayloadBidHeze represents an execution payload bid from a builder for Heze fork.
// This extends the Gloas ExecutionPayloadBid with InclusionListBits (EIP-7805 FOCIL).
type ExecutionPayloadBidHeze struct {
	ParentBlockHash   phase0.Hash32         `ssz-size:"32"`
	ParentBlockRoot   phase0.Root           `ssz-size:"32"`
	BlockHash         phase0.Hash32         `ssz-size:"32"`
	PrevRandao        phase0.Hash32         `ssz-size:"32"`
	FeeRecipient      [20]byte              `ssz-size:"20"`
	GasLimit          uint64
	BuilderIndex      uint64
	Slot              phase0.Slot
	Value             uint64
	ExecutionPayment  uint64
	BlobKZGCommitments []deneb.KZGCommitment `dynssz-max:"MAX_BLOB_COMMITMENTS_PER_BLOCK" ssz-max:"4096" ssz-size:"?,48"`
	// InclusionListBits is a BitVector[16] indicating which IL committee members' ILs are satisfied
	InclusionListBits [2]byte               `ssz-size:"2"`
}

// SignedExecutionPayloadBid represents a signed execution payload bid for Gloas.
type SignedExecutionPayloadBid struct {
	Message   *ExecutionPayloadBid
	Signature phase0.BLSSignature `ssz-size:"96"`
}

// SignedExecutionPayloadBidHeze represents a signed execution payload bid for Heze.
type SignedExecutionPayloadBidHeze struct {
	Message   *ExecutionPayloadBidHeze
	Signature phase0.BLSSignature `ssz-size:"96"`
}