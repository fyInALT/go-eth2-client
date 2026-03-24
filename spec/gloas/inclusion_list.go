// Copyright © 2024 Attestant Limited.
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
	"github.com/attestantio/go-eth2-client/spec/phase0"
)

// InclusionList represents an inclusion list from an IL committee member.
// Defined in EIP-7805 (FOCIL - Fork-choice enforced Inclusion Lists)
//
// Each slot, a committee of 16 validators (IL_COMMITTEE_SIZE) is selected to build
// inclusion lists. These lists contain transactions that must be included in the
// next block to be considered valid by the fork-choice.
type InclusionList struct {
	// Slot is the slot for which this inclusion list is intended
	Slot phase0.Slot `json:"slot"`
	// ValidatorIndex is the index of the validator in the IL committee
	ValidatorIndex phase0.ValidatorIndex `json:"validator_index"`
	// InclusionListCommitteeRoot is the root of the IL committee for this slot
	InclusionListCommitteeRoot phase0.Root `json:"inclusion_list_committee_root" ssz-size:"32"`
	// Transactions is the list of transactions to be included (max 8 KiB total)
	Transactions [][]byte `json:"transactions" ssz-max:"1048576,1073741824"` // MAX_TRANSACTIONS_PER_PAYLOAD
}

// SignedInclusionList wraps an InclusionList with a BLS signature.
// The signature is created over the SSZ-encoded InclusionList using
// the DOMAIN_IL_COMMITTEE domain.
type SignedInclusionList struct {
	Message   *InclusionList       `json:"message"`
	Signature phase0.BLSSignature `json:"signature" ssz-size:"96"`
}

// InclusionListBits represents the BitVector[16] indicating which ILs are satisfied.
// Each bit corresponds to a committee member (index 0-15). A set bit indicates that
// the corresponding IL was satisfied in the block.
//
// Stored as [2]byte (16 bits = 2 bytes) with little-endian bit ordering.
type InclusionListBits [2]byte

// IsSet returns true if the bit at the given index (0-15) is set.
func (b InclusionListBits) IsSet(index int) bool {
	if index < 0 || index >= 16 {
		return false
	}
	byteIndex := index / 8
	bitIndex := uint(index % 8)
	return (b[byteIndex] & (1 << bitIndex)) != 0
}

// Set sets the bit at the given index (0-15).
func (b *InclusionListBits) Set(index int) {
	if index < 0 || index >= 16 {
		return
	}
	byteIndex := index / 8
	bitIndex := uint(index % 8)
	b[byteIndex] |= (1 << bitIndex)
}

// Clear clears the bit at the given index (0-15).
func (b *InclusionListBits) Clear(index int) {
	if index < 0 || index >= 16 {
		return
	}
	byteIndex := index / 8
	bitIndex := uint(index % 8)
	b[byteIndex] &^= (1 << bitIndex)
}

// SetCount returns the number of bits set (number of satisfied ILs).
func (b InclusionListBits) SetCount() int {
	count := 0
	for i := 0; i < 16; i++ {
		if b.IsSet(i) {
			count++
		}
	}
	return count
}

// AllSet returns true if all 16 bits are set (all ILs satisfied).
func (b InclusionListBits) AllSet() bool {
	return b.SetCount() == 16
}

// NoneSet returns true if no bits are set (no ILs satisfied).
func (b InclusionListBits) NoneSet() bool {
	return b[0] == 0 && b[1] == 0
}

// ToSlice returns a slice of indices where bits are set.
func (b InclusionListBits) ToSlice() []int {
	indices := make([]int, 0, 16)
	for i := 0; i < 16; i++ {
		if b.IsSet(i) {
			indices = append(indices, i)
		}
	}
	return indices
}

// FromSlice creates InclusionListBits from a slice of indices.
func InclusionListBitsFromSlice(indices []int) InclusionListBits {
	var bits InclusionListBits
	for _, idx := range indices {
		bits.Set(idx)
	}
	return bits
}

// ILCommitteeSize is the number of validators in the IL committee per slot.
const ILCommitteeSize = 16

// MaxBytesPerInclusionList is the maximum size of an inclusion list in bytes (8 KiB).
const MaxBytesPerInclusionList = 8192