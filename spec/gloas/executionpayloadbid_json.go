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
	"strconv"
	"strings"

	"github.com/attestantio/go-eth2-client/spec/deneb"
	"github.com/attestantio/go-eth2-client/spec/phase0"
	pkgerrors "github.com/pkg/errors"
)

// executionPayloadBidJSON is the JSON representation for Gloas.
type executionPayloadBidJSON struct {
	ParentBlockHash   string   `json:"parent_block_hash"`
	ParentBlockRoot   string   `json:"parent_block_root"`
	BlockHash         string   `json:"block_hash"`
	PrevRandao        string   `json:"prev_randao"`
	FeeRecipient      string   `json:"fee_recipient"`
	GasLimit          string   `json:"gas_limit"`
	BuilderIndex      string   `json:"builder_index"`
	Slot              string   `json:"slot"`
	Value             string   `json:"value"`
	ExecutionPayment  string   `json:"execution_payment"`
	BlobKZGCommitments []string `json:"blob_kzg_commitments"`
}

// executionPayloadBidHezeJSON is the JSON representation for Heze.
type executionPayloadBidHezeJSON struct {
	ParentBlockHash   string   `json:"parent_block_hash"`
	ParentBlockRoot   string   `json:"parent_block_root"`
	BlockHash         string   `json:"block_hash"`
	PrevRandao        string   `json:"prev_randao"`
	FeeRecipient      string   `json:"fee_recipient"`
	GasLimit          string   `json:"gas_limit"`
	BuilderIndex      string   `json:"builder_index"`
	Slot              string   `json:"slot"`
	Value             string   `json:"value"`
	ExecutionPayment  string   `json:"execution_payment"`
	BlobKZGCommitments []string `json:"blob_kzg_commitments"`
	InclusionListBits string   `json:"inclusion_list_bits"`
}

// UnmarshalJSON implements json.Unmarshaler for ExecutionPayloadBid.
func (b *ExecutionPayloadBid) UnmarshalJSON(input []byte) error {
	var raw executionPayloadBidJSON
	if err := json.Unmarshal(input, &raw); err != nil {
		return pkgerrors.Wrap(err, "invalid JSON")
	}
	return b.unpack(&raw)
}

func (b *ExecutionPayloadBid) unpack(raw *executionPayloadBidJSON) error {
	if err := decodeHexToBytes(raw.ParentBlockHash, b.ParentBlockHash[:], 32, "parent_block_hash"); err != nil {
		return err
	}
	if err := decodeHexToBytes(raw.ParentBlockRoot, b.ParentBlockRoot[:], 32, "parent_block_root"); err != nil {
		return err
	}
	if err := decodeHexToBytes(raw.BlockHash, b.BlockHash[:], 32, "block_hash"); err != nil {
		return err
	}
	if err := decodeHexToBytes(raw.PrevRandao, b.PrevRandao[:], 32, "prev_randao"); err != nil {
		return err
	}
	if err := decodeHexToBytes(raw.FeeRecipient, b.FeeRecipient[:], 20, "fee_recipient"); err != nil {
		return err
	}

	gasLimit, err := strconv.ParseUint(raw.GasLimit, 10, 64)
	if err != nil {
		return pkgerrors.Wrap(err, "gas_limit")
	}
	b.GasLimit = gasLimit

	builderIndex, err := strconv.ParseUint(raw.BuilderIndex, 10, 64)
	if err != nil {
		return pkgerrors.Wrap(err, "builder_index")
	}
	b.BuilderIndex = builderIndex

	slot, err := strconv.ParseUint(raw.Slot, 10, 64)
	if err != nil {
		return pkgerrors.Wrap(err, "slot")
	}
	b.Slot = phase0.Slot(slot)

	value, err := strconv.ParseUint(raw.Value, 10, 64)
	if err != nil {
		return pkgerrors.Wrap(err, "value")
	}
	b.Value = value

	execPayment, err := strconv.ParseUint(raw.ExecutionPayment, 10, 64)
	if err != nil {
		return pkgerrors.Wrap(err, "execution_payment")
	}
	b.ExecutionPayment = execPayment

	if len(raw.BlobKZGCommitments) > 0 {
		b.BlobKZGCommitments = make([]deneb.KZGCommitment, len(raw.BlobKZGCommitments))
		for i, commitment := range raw.BlobKZGCommitments {
			if err := decodeHexToBytes(commitment, b.BlobKZGCommitments[i][:], 48, fmt.Sprintf("blob_kzg_commitments[%d]", i)); err != nil {
				return err
			}
		}
	}

	return nil
}

// UnmarshalJSON implements json.Unmarshaler for ExecutionPayloadBidHeze.
func (b *ExecutionPayloadBidHeze) UnmarshalJSON(input []byte) error {
	var raw executionPayloadBidHezeJSON
	if err := json.Unmarshal(input, &raw); err != nil {
		return pkgerrors.Wrap(err, "invalid JSON")
	}
	return b.unpackHeze(&raw)
}

func (b *ExecutionPayloadBidHeze) unpackHeze(raw *executionPayloadBidHezeJSON) error {
	if err := decodeHexToBytes(raw.ParentBlockHash, b.ParentBlockHash[:], 32, "parent_block_hash"); err != nil {
		return err
	}
	if err := decodeHexToBytes(raw.ParentBlockRoot, b.ParentBlockRoot[:], 32, "parent_block_root"); err != nil {
		return err
	}
	if err := decodeHexToBytes(raw.BlockHash, b.BlockHash[:], 32, "block_hash"); err != nil {
		return err
	}
	if err := decodeHexToBytes(raw.PrevRandao, b.PrevRandao[:], 32, "prev_randao"); err != nil {
		return err
	}
	if err := decodeHexToBytes(raw.FeeRecipient, b.FeeRecipient[:], 20, "fee_recipient"); err != nil {
		return err
	}

	gasLimit, err := strconv.ParseUint(raw.GasLimit, 10, 64)
	if err != nil {
		return pkgerrors.Wrap(err, "gas_limit")
	}
	b.GasLimit = gasLimit

	builderIndex, err := strconv.ParseUint(raw.BuilderIndex, 10, 64)
	if err != nil {
		return pkgerrors.Wrap(err, "builder_index")
	}
	b.BuilderIndex = builderIndex

	slot, err := strconv.ParseUint(raw.Slot, 10, 64)
	if err != nil {
		return pkgerrors.Wrap(err, "slot")
	}
	b.Slot = phase0.Slot(slot)

	value, err := strconv.ParseUint(raw.Value, 10, 64)
	if err != nil {
		return pkgerrors.Wrap(err, "value")
	}
	b.Value = value

	execPayment, err := strconv.ParseUint(raw.ExecutionPayment, 10, 64)
	if err != nil {
		return pkgerrors.Wrap(err, "execution_payment")
	}
	b.ExecutionPayment = execPayment

	if len(raw.BlobKZGCommitments) > 0 {
		b.BlobKZGCommitments = make([]deneb.KZGCommitment, len(raw.BlobKZGCommitments))
		for i, commitment := range raw.BlobKZGCommitments {
			if err := decodeHexToBytes(commitment, b.BlobKZGCommitments[i][:], 48, fmt.Sprintf("blob_kzg_commitments[%d]", i)); err != nil {
				return err
			}
		}
	}

	if err := decodeHexToBytes(raw.InclusionListBits, b.InclusionListBits[:], 2, "inclusion_list_bits"); err != nil {
		return err
	}

	return nil
}

// decodeHexToBytes decodes a hex string to a byte slice of the expected length.
func decodeHexToBytes(hexStr string, dest []byte, expectedLen int, fieldName string) error {
	if hexStr == "" {
		return fmt.Errorf("%s missing", fieldName)
	}
	decoded, err := hex.DecodeString(strings.TrimPrefix(hexStr, "0x"))
	if err != nil {
		return pkgerrors.Wrap(err, fieldName)
	}
	if len(decoded) != expectedLen {
		return fmt.Errorf("%s length %d != %d", fieldName, len(decoded), expectedLen)
	}
	copy(dest, decoded)
	return nil
}