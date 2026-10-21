package rpcclient

import (
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strconv"
)

func (c *Client) btgActivationHeight() (uint32, bool) {
	if c == nil || c.config == nil || c.config.BTGActivationHeight == nil {
		return 0, false
	}
	return *c.config.BTGActivationHeight, true
}

// normalizeBTGVerbose projects Core's numeric nonceUint32 into the compatible
// btcjson result. Its 256-bit nonce is validated here but remains losslessly
// available only through the raw BTG header, never reconstructed from this view.
func (c *Client) normalizeBTGVerbose(result []byte) ([]byte, error) {
	if _, enabled := c.btgActivationHeight(); !enabled {
		return result, nil
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(result, &fields); err != nil {
		return nil, err
	}
	var nonce string
	if err := json.Unmarshal(fields["nonce"], &nonce); err != nil {
		return nil, fmt.Errorf("invalid BTG verbose nonce: %w", err)
	}
	if len(nonce) != 64 {
		return nil, fmt.Errorf("invalid BTG verbose nonce length")
	}
	fullNonce, err := hex.DecodeString(nonce)
	if err != nil || len(fullNonce) != 32 {
		return nil, fmt.Errorf("invalid BTG verbose nonce encoding")
	}
	var lowNonce *uint32
	if err := json.Unmarshal(fields["nonceUint32"], &lowNonce); err != nil {
		return nil, fmt.Errorf("invalid BTG nonceUint32: %w", err)
	}
	if lowNonce == nil {
		return nil, fmt.Errorf("BTG nonceUint32 must be numeric")
	}
	if binary.BigEndian.Uint32(fullNonce[28:]) != *lowNonce {
		return nil, fmt.Errorf("BTG verbose nonce fields disagree")
	}
	fields["nonce"] = json.RawMessage(strconv.FormatUint(uint64(*lowNonce), 10))
	return json.Marshal(fields)
}
