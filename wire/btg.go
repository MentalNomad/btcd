// Copyright (c) 2026 The BTG Lightning contributors
// Use of this source code is governed by an ISC license that can be found in
// the LICENSE file.

package wire

import (
	"bytes"
	"io"
	"time"
)

// MaxBTGSolutionSize bounds the supported deployed Equihash solution encoding.
// Equihash(200,9) uses 1344 bytes; later BTG and regtest parameters use less.
const MaxBTGSolutionSize = 1344

// BTGHeaderData preserves the additional fields in Core's extended RPC header.
// ActivationHeight is supplied by the selected network, not serialized. Core
// uses extended RPC encoding even before activation, but legacy hashing there.
type BTGHeaderData struct {
	Height           uint32
	Reserved         [7]uint32
	Nonce            [32]byte
	Solution         []byte
	ActivationHeight uint32
}

func copyBTGHeaderData(data *BTGHeaderData) *BTGHeaderData {
	if data == nil {
		return nil
	}
	cloned := *data
	cloned.Solution = append([]byte(nil), data.Solution...)
	return &cloned
}

// DeserializeBTG reads Core's full extended header encoding. The caller must
// provide the pinned network's BTG activation height. Bitcoin decoding defaults
// remain unchanged. A failed decode clears the receiver.
func (h *BlockHeader) DeserializeBTG(r io.Reader, activationHeight uint32) error {
	*h = BlockHeader{}
	var decoded BlockHeader
	data := &BTGHeaderData{ActivationHeight: activationHeight}
	if err := readElements(r, &decoded.Version, &decoded.PrevBlock,
		&decoded.MerkleRoot, &data.Height); err != nil {

		return err
	}
	for i := range data.Reserved {
		if err := readElement(r, &data.Reserved[i]); err != nil {
			return err
		}
	}
	var timestamp uint32
	if err := readElements(r, &timestamp, &decoded.Bits); err != nil {
		return err
	}
	if _, err := io.ReadFull(r, data.Nonce[:]); err != nil {
		return err
	}
	var err error
	data.Solution, err = ReadVarBytes(r, 0, MaxBTGSolutionSize,
		"BTG Equihash solution")
	if err != nil {
		return err
	}
	decoded.Timestamp = time.Unix(int64(timestamp), 0)
	decoded.Nonce = littleEndian.Uint32(data.Nonce[:4])
	decoded.BTG = data
	*h = decoded
	return nil
}

func writeBTGBlockHeader(w io.Writer, h *BlockHeader) error {
	if len(h.BTG.Solution) > MaxBTGSolutionSize {
		return messageError("writeBTGBlockHeader", "oversized BTG solution")
	}
	return writeBTGBlockHeaderFields(w, h)
}

// writeBTGBlockHeaderFields serializes every field without an allocation bound.
// Hashing already-constructed metadata must commit to all bytes even when it
// would be rejected by the bounded wire encoder. No encode error may be hidden
// by substituting a partial/empty byte string as the block identifier.
func writeBTGBlockHeaderFields(w io.Writer, h *BlockHeader) error {
	data := h.BTG
	if err := writeElements(w, h.Version, &h.PrevBlock, &h.MerkleRoot,
		data.Height); err != nil {

		return err
	}
	for _, reserved := range data.Reserved {
		if err := writeElement(w, reserved); err != nil {
			return err
		}
	}
	if err := writeElements(w, uint32(h.Timestamp.Unix()), h.Bits); err != nil {
		return err
	}
	if _, err := w.Write(data.Nonce[:]); err != nil {
		return err
	}
	return WriteVarBytes(w, 0, data.Solution)
}

// SerializeSize returns the size of the header's selected encoding. A header
// with BTG metadata always serializes using the full extended RPC format.
func (h *BlockHeader) SerializeSize() int {
	if h.BTG == nil {
		return blockHeaderLen
	}
	return 140 + VarIntSerializeSize(uint64(len(h.BTG.Solution))) +
		len(h.BTG.Solution)
}

// DeserializeBTG decodes a Core extended block using the existing transaction
// decoder and its witness/count checks. A failed decode clears the receiver.
func (msg *MsgBlock) DeserializeBTG(r io.Reader, activationHeight uint32) error {
	*msg = MsgBlock{}
	var header BlockHeader
	if err := header.DeserializeBTG(r, activationHeight); err != nil {
		return err
	}

	// Reuse the maintained block/transaction decoder after translating only
	// the header to its legacy envelope. Restore the lossless header below.
	legacy := header
	legacy.BTG = nil
	var envelope bytes.Buffer
	if err := legacy.Serialize(&envelope); err != nil {
		return err
	}
	var decoded MsgBlock
	if err := decoded.Deserialize(io.MultiReader(&envelope, r)); err != nil {
		return err
	}
	decoded.Header = header
	*msg = decoded
	return nil
}
