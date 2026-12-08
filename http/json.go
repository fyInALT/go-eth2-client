// Copyright © 2023 Attestant Limited.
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

package http

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/pk910/dynamic-ssz/sszutils"
	"io"

	"github.com/ethpandaops/go-eth2-client/spec/phase0"
	"github.com/huandu/go-clone"
)

func decodeJSONResponse[T any](body io.Reader, res T) (T, map[string]any, error) {
	if body == nil {
		return res, nil, errors.New("no body to read")
	}

	decoded := make(map[string]json.RawMessage)

	if err := json.NewDecoder(body).Decode(&decoded); err != nil {
		return res, nil, errors.Join(errors.New("failed to parse JSON"), err)
	}

	data, isCorrectType := clone.Clone(res).(T)
	if !isCorrectType {
		return res, nil, ErrIncorrectType
	}

	metadata := make(map[string]any)

	for k, v := range decoded {
		switch k {
		case "data":
			err := json.Unmarshal(v, &data)
			if err != nil {
				return res, nil, errors.Join(errors.New("failed to unmarshal data"), err)
			}
		case "dependent_root":
			var val phase0.Root

			err := json.Unmarshal(v, &val)
			if err != nil {
				return res, nil, errors.Join(errors.New("failed to unmarshal dependent root"), err)
			}

			metadata[k] = val
		default:
			var val any

			err := json.Unmarshal(v, &val)
			if err != nil {
				return res, nil, errors.Join(fmt.Errorf("failed to unmarshal metadata %s", k), err)
			}

			metadata[k] = val
		}
	}

	return data, metadata, nil
}

// decodeAgnosticJSONResponse extracts the Beacon API data wrapper and uses the
// request's own spec snapshot, without mutating process-global profile state.
func decodeAgnosticJSONResponse(body []byte, dst interface {
	UnmarshalJSONWithSpecs([]byte, sszutils.DynamicSpecs) error
}, ds sszutils.DynamicSpecs) (map[string]any, error) {
	data, metadata, err := decodeJSONResponse(bytes.NewReader(body), json.RawMessage{})
	if err != nil {
		return nil, err
	}
	if len(data) == 0 || bytes.Equal(data, []byte("null")) {
		return nil, errors.New("missing Beacon API data")
	}
	if err := dst.UnmarshalJSONWithSpecs(data, ds); err != nil {
		return nil, err
	}
	return metadata, nil
}
