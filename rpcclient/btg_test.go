package rpcclient

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/btcsuite/btcd/wire"
)

func btgTestResponse(t *testing.T, value interface{}) chan *Response {
	t.Helper()
	data, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	response := make(chan *Response, 1)
	response <- &Response{result: data}
	return response
}

func TestBTGCoreRPCDecoding(t *testing.T) {
	// Share the authoritative public Core wire fixture instead of creating
	// another expected serialization with the same decoder being tested.
	data, err := os.ReadFile("../wire/testdata/btg_headers.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		ActivationHeight uint32 `json:"activation_height"`
		Headers          []struct {
			Hash     string `json:"hash"`
			Raw      string `json:"raw"`
			RawBlock string `json:"raw_block"`
		} `json:"headers"`
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	client := &Client{config: &ConnConfig{BTGActivationHeight: &fixture.ActivationHeight}}
	oversizedHeader := FutureGetBlockHeaderResult{client: client, hash: "invalid",
		Response: btgTestResponse(t, strings.Repeat("00", 140+3+wire.MaxBTGSolutionSize+1))}
	if _, err := oversizedHeader.Receive(); err == nil ||
		!strings.Contains(err.Error(), "oversized BTG raw header response") {

		t.Fatalf("header cap did not reject before decoding: %v", err)
	}
	oversizedBlock := FutureGetBlockResult{client: client, hash: "invalid",
		Response: btgTestResponse(t, strings.Repeat("00", wire.MaxBlockPayload+1))}
	if _, err := oversizedBlock.Receive(); err == nil ||
		!strings.Contains(err.Error(), "oversized BTG raw block response") {

		t.Fatalf("block cap did not reject before decoding: %v", err)
	}
	for _, vector := range fixture.Headers {
		t.Run(vector.Hash, func(t *testing.T) {
			header := FutureGetBlockHeaderResult{client: client, hash: vector.Hash,
				Response: btgTestResponse(t, vector.Raw)}
			decoded, err := header.Receive()
			if err != nil || decoded.BlockHash().String() != vector.Hash {
				t.Fatalf("Core raw header: %v", err)
			}
			block := FutureGetBlockResult{client: client, hash: vector.Hash,
				Response: btgTestResponse(t, vector.RawBlock)}
			decodedBlock, err := block.Receive()
			if err != nil || decodedBlock.BlockHash().String() != vector.Hash {
				t.Fatalf("Core raw block: %v", err)
			}
			for _, raw := range []string{vector.Raw + "00", vector.Raw[:len(vector.Raw)-2]} {
				bad := FutureGetBlockHeaderResult{client: client, hash: vector.Hash,
					Response: btgTestResponse(t, raw)}
				if _, err := bad.Receive(); err == nil {
					t.Fatal("accepted malformed raw header")
				}
			}
			for _, raw := range []string{vector.RawBlock + "00", vector.RawBlock[:len(vector.RawBlock)-2]} {
				bad := FutureGetBlockResult{client: client, hash: vector.Hash,
					Response: btgTestResponse(t, raw)}
				if _, err := bad.Receive(); err == nil {
					t.Fatal("accepted malformed raw block")
				}
			}
			badHeader := FutureGetBlockHeaderResult{client: client, hash: "incorrect",
				Response: btgTestResponse(t, vector.Raw)}
			if _, err := badHeader.Receive(); err == nil {
				t.Fatal("accepted wrong requested header hash")
			}
			badBlock := FutureGetBlockResult{client: client, hash: "incorrect",
				Response: btgTestResponse(t, vector.RawBlock)}
			if _, err := badBlock.Receive(); err == nil {
				t.Fatal("accepted wrong requested block hash")
			}
		})
	}
}

func TestBTGVerboseNonceContext(t *testing.T) {
	height := uint32(2000)
	client := &Client{config: &ConnConfig{BTGActivationHeight: &height}}
	valid := []byte(`{"nonce":"0000000000000000000000000000000000000000000000000000000012345678","nonceUint32":305419896}`)
	result, err := client.normalizeBTGVerbose(valid)
	if err != nil {
		t.Fatal(err)
	}
	var normalized struct {
		Nonce uint32 `json:"nonce"`
	}
	if err := json.Unmarshal(result, &normalized); err != nil || normalized.Nonce != 0x12345678 {
		t.Fatal("BTG verbose nonce not projected correctly")
	}
	for _, bad := range []string{
		`{"nonce":1,"nonceUint32":1}`,
		`{"nonce":"00","nonceUint32":0}`,
		`{"nonce":"0000000000000000000000000000000000000000000000000000000012345678","nonceUint32":1}`,
		`{"nonce":"0000000000000000000000000000000000000000000000000000000012345678"}`,
		`{"nonce":"0000000000000000000000000000000000000000000000000000000000000000","nonceUint32":null}`,
	} {
		if _, err := client.normalizeBTGVerbose([]byte(bad)); err == nil {
			t.Fatal("accepted malformed/inconsistent BTG verbose nonce")
		}
	}
	bitcoin := &Client{config: &ConnConfig{}}
	original := []byte(`{"nonce":1234}`)
	unchanged, err := bitcoin.normalizeBTGVerbose(original)
	if err != nil || string(unchanged) != string(original) {
		t.Fatal("Bitcoin verbose behavior changed")
	}
}
