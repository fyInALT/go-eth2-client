package gloas

import (
	"encoding/json"
	"errors"

	"github.com/attestantio/go-eth2-client/spec/phase0"
)

func decodeSignedExecutionPayloadBid[T any](input []byte, legacyField string) (*T, phase0.BLSSignature, error) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(input, &fields); err != nil {
		return nil, phase0.BLSSignature{}, err
	}
	wire := fields["message"]
	if wire == nil {
		wire = fields[legacyField]
	} else if fields[legacyField] != nil {
		return nil, phase0.BLSSignature{}, errors.New("execution payload bid contains two message fields")
	}
	var message *T
	if err := json.Unmarshal(wire, &message); err != nil {
		return nil, phase0.BLSSignature{}, err
	}
	if message == nil {
		return nil, phase0.BLSSignature{}, errors.New("execution payload bid message is missing")
	}

	var signature phase0.BLSSignature
	if err := json.Unmarshal(fields["signature"], &signature); err != nil {
		return nil, phase0.BLSSignature{}, err
	}
	return message, signature, nil
}

func (b *SignedExecutionPayloadBid) UnmarshalJSON(input []byte) error {
	message, signature, err := decodeSignedExecutionPayloadBid[ExecutionPayloadBid](input, "message_gloas")
	if err != nil {
		return err
	}
	b.Message, b.Signature = message, signature
	return nil
}

func (b *SignedExecutionPayloadBidHeze) UnmarshalJSON(input []byte) error {
	message, signature, err := decodeSignedExecutionPayloadBid[ExecutionPayloadBidHeze](input, "message_heze")
	if err != nil {
		return err
	}
	b.Message, b.Signature = message, signature
	return nil
}
