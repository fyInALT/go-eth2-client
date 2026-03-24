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
	"encoding/json"
	"strconv"

	"github.com/attestantio/go-eth2-client/spec/phase0"
	pkgerrors "github.com/pkg/errors"
)

// beaconBlockJSON is the spec representation for Gloas.
type beaconBlockJSON struct {
	Slot          string          `json:"slot"`
	ProposerIndex string          `json:"proposer_index"`
	ParentRoot    string          `json:"parent_root"`
	StateRoot     string          `json:"state_root"`
	Body          json.RawMessage `json:"body"`
}

// beaconBlockHezeJSON is the spec representation for Heze.
type beaconBlockHezeJSON struct {
	Slot          string          `json:"slot"`
	ProposerIndex string          `json:"proposer_index"`
	ParentRoot    string          `json:"parent_root"`
	StateRoot     string          `json:"state_root"`
	Body          json.RawMessage `json:"body"`
}

// UnmarshalJSON implements json.Unmarshaler for BeaconBlock (Gloas).
func (b *BeaconBlock) UnmarshalJSON(input []byte) error {
	var raw beaconBlockJSON
	if err := json.Unmarshal(input, &raw); err != nil {
		return pkgerrors.Wrap(err, "invalid JSON")
	}

	return b.unpack(&raw)
}

func (b *BeaconBlock) unpack(raw *beaconBlockJSON) error {
	slot, err := strconv.ParseUint(raw.Slot, 10, 64)
	if err != nil {
		return pkgerrors.Wrap(err, "slot")
	}
	b.Slot = phase0.Slot(slot)

	proposerIndex, err := strconv.ParseUint(raw.ProposerIndex, 10, 64)
	if err != nil {
		return pkgerrors.Wrap(err, "proposer_index")
	}
	b.ProposerIndex = phase0.ValidatorIndex(proposerIndex)

	if err := b.ParentRoot.UnmarshalJSON([]byte(`"` + raw.ParentRoot + `"`)); err != nil {
		return pkgerrors.Wrap(err, "parent_root")
	}

	if err := b.StateRoot.UnmarshalJSON([]byte(`"` + raw.StateRoot + `"`)); err != nil {
		return pkgerrors.Wrap(err, "state_root")
	}

	b.Body = &BeaconBlockBody{}
	if err := json.Unmarshal(raw.Body, b.Body); err != nil {
		return pkgerrors.Wrap(err, "body")
	}

	return nil
}

// UnmarshalJSON implements json.Unmarshaler for BeaconBlockHeze.
func (b *BeaconBlockHeze) UnmarshalJSON(input []byte) error {
	var raw beaconBlockHezeJSON
	if err := json.Unmarshal(input, &raw); err != nil {
		return pkgerrors.Wrap(err, "invalid JSON")
	}

	return b.unpackHeze(&raw)
}

func (b *BeaconBlockHeze) unpackHeze(raw *beaconBlockHezeJSON) error {
	slot, err := strconv.ParseUint(raw.Slot, 10, 64)
	if err != nil {
		return pkgerrors.Wrap(err, "slot")
	}
	b.Slot = phase0.Slot(slot)

	proposerIndex, err := strconv.ParseUint(raw.ProposerIndex, 10, 64)
	if err != nil {
		return pkgerrors.Wrap(err, "proposer_index")
	}
	b.ProposerIndex = phase0.ValidatorIndex(proposerIndex)

	if err := b.ParentRoot.UnmarshalJSON([]byte(`"` + raw.ParentRoot + `"`)); err != nil {
		return pkgerrors.Wrap(err, "parent_root")
	}

	if err := b.StateRoot.UnmarshalJSON([]byte(`"` + raw.StateRoot + `"`)); err != nil {
		return pkgerrors.Wrap(err, "state_root")
	}

	b.Body = &BeaconBlockBodyHeze{}
	if err := json.Unmarshal(raw.Body, b.Body); err != nil {
		return pkgerrors.Wrap(err, "body")
	}

	return nil
}