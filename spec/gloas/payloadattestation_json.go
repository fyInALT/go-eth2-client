// Copyright © 2026 ETH2030 contributors.
// SPDX-License-Identifier: Apache-2.0

package gloas

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/attestantio/go-eth2-client/spec/phase0"
)

type payloadAttestationJSON struct {
	AggregationBits json.RawMessage        `json:"aggregation_bits"`
	Data            PayloadAttestationData `json:"data"`
	Signature       phase0.BLSSignature    `json:"signature"`
}

func (a *PayloadAttestation) UnmarshalJSON(input []byte) error {
	var raw payloadAttestationJSON
	if err := json.Unmarshal(input, &raw); err != nil {
		return err
	}
	var bits []byte
	if len(raw.AggregationBits) > 0 && raw.AggregationBits[0] == '"' {
		var encoded string
		if err := json.Unmarshal(raw.AggregationBits, &encoded); err != nil {
			return err
		}
		if !strings.HasPrefix(encoded, "0x") {
			return fmt.Errorf("payload attestation aggregation bits lack 0x prefix")
		}
		decoded, err := hex.DecodeString(encoded[2:])
		if err != nil {
			return err
		}
		bits = decoded
	} else if err := json.Unmarshal(raw.AggregationBits, &bits); err != nil {
		return err
	}
	if len(bits) != len(a.AggregationBits) {
		return fmt.Errorf("payload attestation aggregation bits have length %d, want %d", len(bits), len(a.AggregationBits))
	}
	copy(a.AggregationBits[:], bits)
	a.Data, a.Signature = raw.Data, raw.Signature
	return nil
}

func (a *PayloadAttestationData) UnmarshalJSON(input []byte) error {
	type fields PayloadAttestationData
	var raw struct {
		*fields
		Slot json.RawMessage `json:"slot"`
	}
	raw.fields = (*fields)(a)
	if err := json.Unmarshal(input, &raw); err != nil {
		return err
	}
	if len(raw.Slot) > 0 && raw.Slot[0] == '"' {
		var quoted string
		if err := json.Unmarshal(raw.Slot, &quoted); err != nil {
			return err
		}
		slot, err := strconv.ParseUint(quoted, 10, 64)
		if err != nil {
			return err
		}
		a.Slot = phase0.Slot(slot)
		return nil
	}
	return json.Unmarshal(raw.Slot, &a.Slot)
}
