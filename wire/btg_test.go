package wire

import (
	"bytes"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"testing"

	"github.com/btcsuite/btcd/chaincfg/chainhash"
)

//go:embed testdata/btg_headers.json
var btgHeaderFixture []byte

func TestBTGCoreHeadersAndBlocks(t *testing.T) {
	var fixture struct {
		ActivationHeight uint32 `json:"activation_height"`
		Headers          []struct {
			Height   uint32 `json:"height"`
			Hash     string `json:"hash"`
			Raw      string `json:"raw"`
			RawBlock string `json:"raw_block"`
		} `json:"headers"`
	}
	if err := json.Unmarshal(btgHeaderFixture, &fixture); err != nil {
		t.Fatal(err)
	}
	if fixture.ActivationHeight != 2000 || len(fixture.Headers) != 5 {
		t.Fatal("unexpected Core fixture contract")
	}
	for _, vector := range fixture.Headers {
		t.Run(vector.Hash, func(t *testing.T) {
			raw, err := hex.DecodeString(vector.Raw)
			if err != nil {
				t.Fatal(err)
			}
			var header BlockHeader
			reader := bytes.NewReader(raw)
			if err := header.DeserializeBTG(reader, fixture.ActivationHeight); err != nil {
				t.Fatal(err)
			}
			if reader.Len() != 0 || header.BTG.Height != vector.Height {
				t.Fatal("header not decoded losslessly")
			}
			if header.BlockHash().String() != vector.Hash {
				t.Fatalf("Core hash mismatch at %d: %v", vector.Height, header.BlockHash())
			}
			var encoded bytes.Buffer
			if err := header.Serialize(&encoded); err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(encoded.Bytes(), raw) || header.SerializeSize() != len(raw) {
				t.Fatal("header encoding/size mismatch")
			}
			for size := 0; size < len(raw); size++ {
				bad := header
				if err := bad.DeserializeBTG(bytes.NewReader(raw[:size]), 2000); err == nil {
					t.Fatalf("accepted truncated header of %d bytes", size)
				}
				if bad.BTG != nil {
					t.Fatal("failed decode retained stale BTG metadata")
				}
			}

			blockRaw, err := hex.DecodeString(vector.RawBlock)
			if err != nil {
				t.Fatal(err)
			}
			var block MsgBlock
			reader = bytes.NewReader(blockRaw)
			if err := block.DeserializeBTG(reader, 2000); err != nil {
				t.Fatal(err)
			}
			if reader.Len() != 0 || block.BlockHash().String() != vector.Hash {
				t.Fatal("block hash/length mismatch")
			}
			if len(block.Transactions) != 1 || block.Transactions[0].TxHash() != block.Header.MerkleRoot {
				t.Fatal("fixture coinbase/merkle mismatch")
			}
			encoded.Reset()
			if err := block.Serialize(&encoded); err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(encoded.Bytes(), blockRaw) || block.SerializeSize() != len(blockRaw) {
				t.Fatal("block encoding/size mismatch")
			}
			copyBlock := block.Copy()
			constructed := NewMsgBlock(&block.Header)
			copyBlock.Header.BTG.Height++
			if block.Header.BTG.Height != vector.Height {
				t.Fatal("copy aliases BTG metadata")
			}
			if len(copyBlock.Header.BTG.Solution) > 0 {
				copyBlock.Header.BTG.Solution[0] ^= 1
				if bytes.Equal(copyBlock.Header.BTG.Solution, block.Header.BTG.Solution) {
					t.Fatal("copy aliases solution bytes")
				}
			}
			constructed.Header.BTG.Height++
			constructed.Header.BTG.Nonce[0] ^= 1
			if block.Header.BTG.Height != vector.Height || constructed.Header.BTG.Nonce == block.Header.BTG.Nonce {
				t.Fatal("constructor aliases BTG metadata")
			}
			if len(constructed.Header.BTG.Solution) > 0 {
				constructed.Header.BTG.Solution[0] ^= 1
				if bytes.Equal(constructed.Header.BTG.Solution, block.Header.BTG.Solution) {
					t.Fatal("constructor aliases solution bytes")
				}
			}

			// Bitcoin decoding on a reused receiver must not retain a stale
			// chain context. Bitcoin's wire defaults remain 80 bytes.
			legacy := header
			legacy.BTG = nil
			encoded.Reset()
			if err := legacy.Serialize(&encoded); err != nil {
				t.Fatal(err)
			}
			if encoded.Len() != 80 {
				t.Fatal("Bitcoin envelope changed")
			}
			if err := header.Deserialize(&encoded); err != nil {
				t.Fatal(err)
			}
			if header.BTG != nil {
				t.Fatal("Bitcoin decode retained BTG context")
			}

			// CompactSize must be canonical; solutions are bounded before
			// allocation. Every fixture has the fixed 140-byte prefix.
			for _, length := range [][]byte{{0xfd, 0, 0}, {0xfd, 0x41, 0x05}} {
				bad := append(append([]byte(nil), raw[:140]...), length...)
				if err := header.DeserializeBTG(bytes.NewReader(bad), 2000); err == nil {
					t.Fatal("accepted noncanonical/oversized solution length")
				}
			}
			if vector.Height >= fixture.ActivationHeight {
				oversized := block.Copy().Header
				oversized.BTG.Solution = bytes.Repeat([]byte{0xab}, MaxBTGSolutionSize+1)
				var full bytes.Buffer
				full.Write(raw[:140])
				if err := WriteVarBytes(&full, 0, oversized.BTG.Solution); err != nil {
					t.Fatal(err)
				}
				if oversized.BlockHash() != chainhash.DoubleHashH(full.Bytes()) {
					t.Fatal("hash discarded fields on oversized metadata")
				}
				if err := oversized.Serialize(&bytes.Buffer{}); err == nil {
					t.Fatal("wire encoder accepted oversized solution")
				}
			}
		})
	}
}
