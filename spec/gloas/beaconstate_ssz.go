// Copyright © 2025 Attestant Limited.
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package gloas

import (
	"errors"

	"github.com/attestantio/go-eth2-client/spec/phase0"
	ssz "github.com/ferranbt/fastssz"
)

// ErrNotImplemented is returned when a method is not implemented for Gloas/Heze BeaconState.
var ErrNotImplemented = errors.New("HashTreeRoot/GetTree not implemented for Gloas/Heze BeaconState, use dynssz directly")

// HashTreeRoot returns the hash tree root of the BeaconState.
// Note: This method is not fully implemented. Use dynssz.HashTreeRoot directly if needed.
func (b *BeaconState) HashTreeRoot() (phase0.Hash32, error) {
	return phase0.Hash32{}, ErrNotImplemented
}

// GetTree returns the SSZ tree of the BeaconState.
// Note: This method is not fully implemented. Use dynssz.GetTree directly if needed.
func (b *BeaconState) GetTree() (*ssz.Node, error) {
	return nil, ErrNotImplemented
}

// HashTreeRoot returns the hash tree root of the BeaconStateHeze.
// Note: This method is not fully implemented. Use dynssz.HashTreeRoot directly if needed.
func (b *BeaconStateHeze) HashTreeRoot() (phase0.Hash32, error) {
	return phase0.Hash32{}, ErrNotImplemented
}

// GetTree returns the SSZ tree of the BeaconStateHeze.
// Note: This method is not fully implemented. Use dynssz.GetTree directly if needed.
func (b *BeaconStateHeze) GetTree() (*ssz.Node, error) {
	return nil, ErrNotImplemented
}