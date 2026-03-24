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
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/attestantio/go-eth2-client/spec/altair"
	"github.com/attestantio/go-eth2-client/spec/phase0"
	pkgerrors "github.com/pkg/errors"
)

// beaconBlockBodyJSON is the spec representation for Gloas.
type beaconBlockBodyJSON struct {
	RANDAOReveal              string           `json:"randao_reveal"`
	ETH1Data                  *phase0.ETH1Data `json:"eth1_data"`
	Graffiti                  string           `json:"graffiti"`
	ProposerSlashings         json.RawMessage  `json:"proposer_slashings"`
	AttesterSlashings         json.RawMessage  `json:"attester_slashings"`
	Attestations              json.RawMessage  `json:"attestations"`
	Deposits                  json.RawMessage  `json:"deposits"`
	VoluntaryExits            json.RawMessage  `json:"voluntary_exits"`
	SyncAggregate             json.RawMessage  `json:"sync_aggregate"`
	BLSToExecutionChanges     json.RawMessage  `json:"bls_to_execution_changes"`
	SignedExecutionPayloadBid json.RawMessage  `json:"signed_execution_payload_bid"`
	PayloadAttestations       json.RawMessage  `json:"payload_attestations"`
}

// beaconBlockBodyHezeJSON is the spec representation for Heze.
type beaconBlockBodyHezeJSON struct {
	RANDAOReveal              string           `json:"randao_reveal"`
	ETH1Data                  *phase0.ETH1Data `json:"eth1_data"`
	Graffiti                  string           `json:"graffiti"`
	ProposerSlashings         json.RawMessage  `json:"proposer_slashings"`
	AttesterSlashings         json.RawMessage  `json:"attester_slashings"`
	Attestations              json.RawMessage  `json:"attestations"`
	Deposits                  json.RawMessage  `json:"deposits"`
	VoluntaryExits            json.RawMessage  `json:"voluntary_exits"`
	SyncAggregate             json.RawMessage  `json:"sync_aggregate"`
	BLSToExecutionChanges     json.RawMessage  `json:"bls_to_execution_changes"`
	SignedExecutionPayloadBid json.RawMessage  `json:"signed_execution_payload_bid"`
	PayloadAttestations       json.RawMessage  `json:"payload_attestations"`
}

// UnmarshalJSON implements json.Unmarshaler for BeaconBlockBody (Gloas).
func (b *BeaconBlockBody) UnmarshalJSON(input []byte) error {
	var raw beaconBlockBodyJSON
	if err := json.Unmarshal(input, &raw); err != nil {
		return pkgerrors.Wrap(err, "invalid JSON")
	}

	return b.unpack(&raw)
}

func (b *BeaconBlockBody) unpack(raw *beaconBlockBodyJSON) error {
	if raw.RANDAOReveal == "" {
		return fmt.Errorf("randao_reveal missing")
	}
	randaoReveal, err := hex.DecodeString(strings.TrimPrefix(raw.RANDAOReveal, "0x"))
	if err != nil {
		return pkgerrors.Wrap(err, "randao_reveal")
	}
	if len(randaoReveal) != phase0.SignatureLength {
		return fmt.Errorf("randao_reveal length %d != %d", len(randaoReveal), phase0.SignatureLength)
	}
	copy(b.RANDAOReveal[:], randaoReveal)

	if raw.ETH1Data == nil {
		return fmt.Errorf("eth1_data missing")
	}
	b.ETH1Data = raw.ETH1Data

	if raw.Graffiti == "" {
		return fmt.Errorf("graffiti missing")
	}
	graffiti, err := hex.DecodeString(strings.TrimPrefix(raw.Graffiti, "0x"))
	if err != nil {
		return pkgerrors.Wrap(err, "graffiti")
	}
	if len(graffiti) != 32 {
		return fmt.Errorf("graffiti length %d != 32", len(graffiti))
	}
	copy(b.Graffiti[:], graffiti)

	if err := json.Unmarshal(raw.ProposerSlashings, &b.ProposerSlashings); err != nil {
		return pkgerrors.Wrap(err, "proposer_slashings")
	}

	if err := json.Unmarshal(raw.AttesterSlashings, &b.AttesterSlashings); err != nil {
		return pkgerrors.Wrap(err, "attester_slashings")
	}

	if err := json.Unmarshal(raw.Attestations, &b.Attestations); err != nil {
		return pkgerrors.Wrap(err, "attestations")
	}

	if err := json.Unmarshal(raw.Deposits, &b.Deposits); err != nil {
		return pkgerrors.Wrap(err, "deposits")
	}

	if err := json.Unmarshal(raw.VoluntaryExits, &b.VoluntaryExits); err != nil {
		return pkgerrors.Wrap(err, "voluntary_exits")
	}

	b.SyncAggregate = &altair.SyncAggregate{}
	if err := json.Unmarshal(raw.SyncAggregate, b.SyncAggregate); err != nil {
		return pkgerrors.Wrap(err, "sync_aggregate")
	}

	if err := json.Unmarshal(raw.BLSToExecutionChanges, &b.BLSToExecutionChanges); err != nil {
		return pkgerrors.Wrap(err, "bls_to_execution_changes")
	}

	b.SignedExecutionPayloadBid = &SignedExecutionPayloadBid{}
	if err := json.Unmarshal(raw.SignedExecutionPayloadBid, b.SignedExecutionPayloadBid); err != nil {
		return pkgerrors.Wrap(err, "signed_execution_payload_bid")
	}

	if err := json.Unmarshal(raw.PayloadAttestations, &b.PayloadAttestations); err != nil {
		return pkgerrors.Wrap(err, "payload_attestations")
	}

	return nil
}

// UnmarshalJSON implements json.Unmarshaler for BeaconBlockBodyHeze.
func (b *BeaconBlockBodyHeze) UnmarshalJSON(input []byte) error {
	var raw beaconBlockBodyHezeJSON
	if err := json.Unmarshal(input, &raw); err != nil {
		return pkgerrors.Wrap(err, "invalid JSON")
	}

	return b.unpackHeze(&raw)
}

func (b *BeaconBlockBodyHeze) unpackHeze(raw *beaconBlockBodyHezeJSON) error {
	if raw.RANDAOReveal == "" {
		return fmt.Errorf("randao_reveal missing")
	}
	randaoReveal, err := hex.DecodeString(strings.TrimPrefix(raw.RANDAOReveal, "0x"))
	if err != nil {
		return pkgerrors.Wrap(err, "randao_reveal")
	}
	if len(randaoReveal) != phase0.SignatureLength {
		return fmt.Errorf("randao_reveal length %d != %d", len(randaoReveal), phase0.SignatureLength)
	}
	copy(b.RANDAOReveal[:], randaoReveal)

	if raw.ETH1Data == nil {
		return fmt.Errorf("eth1_data missing")
	}
	b.ETH1Data = raw.ETH1Data

	if raw.Graffiti == "" {
		return fmt.Errorf("graffiti missing")
	}
	graffiti, err := hex.DecodeString(strings.TrimPrefix(raw.Graffiti, "0x"))
	if err != nil {
		return pkgerrors.Wrap(err, "graffiti")
	}
	if len(graffiti) != 32 {
		return fmt.Errorf("graffiti length %d != 32", len(graffiti))
	}
	copy(b.Graffiti[:], graffiti)

	if err := json.Unmarshal(raw.ProposerSlashings, &b.ProposerSlashings); err != nil {
		return pkgerrors.Wrap(err, "proposer_slashings")
	}

	if err := json.Unmarshal(raw.AttesterSlashings, &b.AttesterSlashings); err != nil {
		return pkgerrors.Wrap(err, "attester_slashings")
	}

	if err := json.Unmarshal(raw.Attestations, &b.Attestations); err != nil {
		return pkgerrors.Wrap(err, "attestations")
	}

	if err := json.Unmarshal(raw.Deposits, &b.Deposits); err != nil {
		return pkgerrors.Wrap(err, "deposits")
	}

	if err := json.Unmarshal(raw.VoluntaryExits, &b.VoluntaryExits); err != nil {
		return pkgerrors.Wrap(err, "voluntary_exits")
	}

	b.SyncAggregate = &altair.SyncAggregate{}
	if err := json.Unmarshal(raw.SyncAggregate, b.SyncAggregate); err != nil {
		return pkgerrors.Wrap(err, "sync_aggregate")
	}

	if err := json.Unmarshal(raw.BLSToExecutionChanges, &b.BLSToExecutionChanges); err != nil {
		return pkgerrors.Wrap(err, "bls_to_execution_changes")
	}

	b.SignedExecutionPayloadBid = &SignedExecutionPayloadBidHeze{}
	if err := json.Unmarshal(raw.SignedExecutionPayloadBid, b.SignedExecutionPayloadBid); err != nil {
		return pkgerrors.Wrap(err, "signed_execution_payload_bid")
	}

	if err := json.Unmarshal(raw.PayloadAttestations, &b.PayloadAttestations); err != nil {
		return pkgerrors.Wrap(err, "payload_attestations")
	}

	return nil
}