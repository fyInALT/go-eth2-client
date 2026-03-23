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

	"github.com/attestantio/go-eth2-client/spec/phase0"
)

// BeaconBlock represents a beacon block for Gloas fork.
type BeaconBlock struct {
	Slot          phase0.Slot          `json:"slot"`
	ProposerIndex phase0.ValidatorIndex `json:"proposer_index"`
	ParentRoot    phase0.Root          `json:"parent_root"`
	StateRoot     phase0.Root          `json:"state_root"`
	Body          *BeaconBlockBody     `json:"body"`
}

// BeaconBlockHeze represents a beacon block for Heze fork.
type BeaconBlockHeze struct {
	Slot          phase0.Slot           `json:"slot"`
	ProposerIndex phase0.ValidatorIndex `json:"proposer_index"`
	ParentRoot    phase0.Root           `json:"parent_root"`
	StateRoot     phase0.Root           `json:"state_root"`
	Body          *BeaconBlockBodyHeze  `json:"body"`
}

// SignedBeaconBlock represents a signed beacon block for Gloas fork.
type SignedBeaconBlock struct {
	Message   *BeaconBlock      `json:"message"`
	Signature phase0.BLSSignature `json:"signature"`
}

// SignedBeaconBlockHeze represents a signed beacon block for Heze fork.
type SignedBeaconBlockHeze struct {
	Message   *BeaconBlockHeze    `json:"message"`
	Signature phase0.BLSSignature `json:"signature"`
}

// HashTreeRoot returns the hash tree root of the beacon block.
// Note: This requires proper SSZ implementation. For now, returns an error.
func (b *BeaconBlock) HashTreeRoot() ([32]byte, error) {
	return [32]byte{}, errors.New("HashTreeRoot not implemented for Gloas blocks - requires SSZ implementation")
}

// HashTreeRoot returns the hash tree root of the beacon block.
// Note: This requires proper SSZ implementation. For now, returns an error.
func (b *BeaconBlockHeze) HashTreeRoot() ([32]byte, error) {
	return [32]byte{}, errors.New("HashTreeRoot not implemented for Heze blocks - requires SSZ implementation")
}

// HashTreeRoot returns the hash tree root of the signed beacon block.
// Note: This requires proper SSZ implementation. For now, returns an error.
func (b *SignedBeaconBlock) HashTreeRoot() ([32]byte, error) {
	return [32]byte{}, errors.New("HashTreeRoot not implemented for Gloas signed blocks - requires SSZ implementation")
}

// HashTreeRoot returns the hash tree root of the signed beacon block.
// Note: This requires proper SSZ implementation. For now, returns an error.
func (b *SignedBeaconBlockHeze) HashTreeRoot() ([32]byte, error) {
	return [32]byte{}, errors.New("HashTreeRoot not implemented for Heze signed blocks - requires SSZ implementation")
}