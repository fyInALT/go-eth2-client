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
	"github.com/attestantio/go-eth2-client/spec/phase0"
)

// PayloadAttestationData represents the data in a payload attestation.
type PayloadAttestationData struct {
	BeaconBlockRoot   phase0.Root `json:"beacon_block_root" ssz-size:"32"`
	Slot              phase0.Slot `json:"slot"`
	PayloadPresent    bool        `json:"payload_present"`
	BlobDataAvailable bool        `json:"blob_data_available"`
}

// PayloadAttestation represents a payload attestation from the Payload Timing Committee.
// This is used in Gloas (EIP-7732 ePBS) and Heze (EIP-7805 FOCIL) forks.
// PTCSize is 512, so aggregation_bits is a BitVector[512] = 64 bytes.
type PayloadAttestation struct {
	AggregationBits [64]byte            `json:"aggregation_bits" ssz-size:"64"` // BitVector[512] = 64 bytes
	Data            PayloadAttestationData `json:"data"`
	Signature       phase0.BLSSignature `json:"signature" ssz-size:"96"`
}