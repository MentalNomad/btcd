package txscript

import (
	"bytes"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"testing"

	"github.com/btcsuite/btcd/btcec/v2"
	"github.com/btcsuite/btcd/btcutil"
	"github.com/btcsuite/btcd/wire"
)

//go:embed testdata/forkid.json
var forkIDFixtureJSON []byte

type forkIDFixture struct {
	Provenance struct {
		CoreSourceCommit string `json:"core_source_commit"`
		CoreBinarySHA256 string `json:"core_binary_sha256"`
	} `json:"provenance"`
	Vectors []struct {
		Label    string `json:"label"`
		Preimage string `json:"preimage"`
		Digest   string `json:"digest"`
		Raw      string `json:"raw"`
	} `json:"vectors"`
}

func loadForkIDFixtures(t *testing.T) map[string]forkIDFixtureVector {
	t.Helper()

	var fixture forkIDFixture
	if err := json.Unmarshal(forkIDFixtureJSON, &fixture); err != nil {
		t.Fatalf("decode ForkID fixtures: %v", err)
	}
	if fixture.Provenance.CoreSourceCommit !=
		"4ca55feaad7958d24593f0980aca20784eb54ebc" {

		t.Fatalf("unexpected Core fixture source %q",
			fixture.Provenance.CoreSourceCommit)
	}
	if fixture.Provenance.CoreBinarySHA256 !=
		"99860773d998c7cb3739ee0fc336e70b4e10a3c73bee618834212fd6ac773244" {

		t.Fatalf("unexpected Core fixture binary hash %q",
			fixture.Provenance.CoreBinarySHA256)
	}

	vectors := make(map[string]forkIDFixtureVector, len(fixture.Vectors))
	for _, vector := range fixture.Vectors {
		vectors[vector.Label] = forkIDFixtureVector{
			preimage: vector.Preimage,
			digest:   vector.Digest,
			raw:      vector.Raw,
		}
	}
	return vectors
}

type forkIDFixtureVector struct {
	preimage string
	digest   string
	raw      string
}

const (
	forkIDTestPrevoutAmount int64 = 5_000_000_000
	forkIDTestKeyHash             = "090251980cd029f0c60f670551d8ae2cce0a4d43"
)

func forkIDTestPkScripts(t *testing.T) (witnessProgram, scriptCode []byte) {
	t.Helper()

	keyHash, err := hex.DecodeString(forkIDTestKeyHash)
	if err != nil {
		t.Fatalf("decode fixture key hash: %v", err)
	}
	witnessProgram = append([]byte{OP_0, OP_DATA_20}, keyHash...)
	scriptCode = append([]byte{
		OP_DUP, OP_HASH160, OP_DATA_20,
	}, keyHash...)
	scriptCode = append(scriptCode, OP_EQUALVERIFY, OP_CHECKSIG)
	return witnessProgram, scriptCode
}

func decodeForkIDTx(t *testing.T, raw string) *wire.MsgTx {
	t.Helper()

	serialized, err := hex.DecodeString(raw)
	if err != nil {
		t.Fatalf("decode fixture transaction: %v", err)
	}
	var tx wire.MsgTx
	if err := tx.Deserialize(bytes.NewReader(serialized)); err != nil {
		t.Fatalf("deserialize fixture transaction: %v", err)
	}
	return &tx
}

func forkIDTestEngine(t *testing.T, raw string, flags ScriptFlags,
	amount int64) (*Engine, *wire.MsgTx) {
	t.Helper()

	prevOutScript, _ := forkIDTestPkScripts(t)
	tx := decodeForkIDTx(t, raw)
	fetcher := NewCannedPrevOutputFetcher(prevOutScript, amount)
	engine, err := NewEngine(prevOutScript, tx, 0, flags, nil, nil, amount,
		fetcher)
	if err != nil {
		t.Fatalf("create script engine: %v", err)
	}
	return engine, tx
}

func runForkIDScript(t *testing.T, raw string, flags ScriptFlags,
	amount int64) error {
	t.Helper()

	engine, _ := forkIDTestEngine(t, raw, flags, amount)
	return engine.Execute()
}

func TestBTGForkIDDigestAndCoreWitness(t *testing.T) {
	vectors := loadForkIDFixtures(t)
	btg, ok := vectors["btg_all"]
	if !ok {
		t.Fatal("BTG all-signature fixture missing")
	}
	bitcoin, ok := vectors["bitcoin_all"]
	if !ok {
		t.Fatal("Bitcoin all-signature fixture missing")
	}

	witnessProgram, scriptCode := forkIDTestPkScripts(t)
	tx := decodeForkIDTx(t, btg.raw)
	if len(tx.TxIn) != 1 || len(tx.TxIn[0].Witness) != 2 {
		t.Fatalf("expected one P2WPKH input, got %d inputs and witness %v",
			len(tx.TxIn), tx.TxIn[0].Witness)
	}
	if got := tx.TxIn[0].Witness[0][len(tx.TxIn[0].Witness[0])-1]; got != byte(SigHashAll|SigHashForkID) {
		t.Fatalf("BTG witness suffix = 0x%x, want 0x41", got)
	}
	if !bytes.Equal(tx.TxIn[0].Witness[1], mustParsePubKey(t,
		"0245ec81225f5cc8e4bde43e828472fe33879799d7db2c382a7feb53d8eee2b524").SerializeCompressed()) {
		t.Fatal("fixture witness public key differs from independent key")
	}

	fetcher := NewCannedPrevOutputFetcher(witnessProgram,
		forkIDTestPrevoutAmount)
	hashCache := NewTxSigHashes(tx, fetcher)
	gotBTG, err := CalcWitnessSigHashForkID(scriptCode, hashCache,
		SigHashAll|SigHashForkID, tx, 0, forkIDTestPrevoutAmount)
	if err != nil {
		t.Fatalf("calculate BTG digest: %v", err)
	}
	wantBTG, _ := hex.DecodeString(btg.digest)
	if !bytes.Equal(gotBTG, wantBTG) {
		t.Fatalf("BTG digest = %x, want Core vector %x", gotBTG, wantBTG)
	}

	gotBitcoin, err := CalcWitnessSigHash(scriptCode, hashCache,
		SigHashAll, tx, 0, forkIDTestPrevoutAmount)
	if err != nil {
		t.Fatalf("calculate Bitcoin digest: %v", err)
	}
	wantBitcoin, _ := hex.DecodeString(bitcoin.digest)
	if !bytes.Equal(gotBitcoin, wantBitcoin) {
		t.Fatalf("Bitcoin digest changed: got %x, want %x", gotBitcoin,
			wantBitcoin)
	}
	if bytes.Equal(gotBTG, gotBitcoin) {
		t.Fatal("BTG and Bitcoin digests unexpectedly match")
	}

	// Bitcoin Core's missing_fork_number vector is the same BIP143 preimage
	// with hash type 0x41 and a zero high-word ForkID. The generic Bitcoin API
	// must preserve this historical undefined-hash-byte behavior; only the
	// explicit BTG API adds ForkID 79 (0x4f41).
	missingForkNumber := vectors["missing_fork_number"]
	gotMissingForkNumber, err := CalcWitnessSigHash(scriptCode, hashCache,
		SigHashAll|SigHashForkID, tx, 0, forkIDTestPrevoutAmount)
	if err != nil {
		t.Fatalf("calculate generic 0x41 digest: %v", err)
	}
	wantMissingForkNumber, _ := hex.DecodeString(missingForkNumber.digest)
	if !bytes.Equal(gotMissingForkNumber, wantMissingForkNumber) {
		t.Fatalf("generic 0x41 digest = %x, want Core missing-fork-number %x",
			gotMissingForkNumber, wantMissingForkNumber)
	}
	if bytes.Equal(gotMissingForkNumber, gotBTG) {
		t.Fatal("generic 0x41 digest unexpectedly includes BTG ForkID 79")
	}

	// A reused BIP143 midstate must yield the same BTG digest as a fresh cache.
	freshDigest, err := CalcWitnessSigHashForkID(scriptCode,
		NewTxSigHashes(tx, fetcher), SigHashAll|SigHashForkID, tx, 0,
		forkIDTestPrevoutAmount)
	if err != nil || !bytes.Equal(freshDigest, gotBTG) {
		t.Fatalf("fresh cache digest = %x, err %v; cached digest = %x",
			freshDigest, err, gotBTG)
	}

	if err := runForkIDScript(t, btg.raw,
		StandardVerifyFlags|ScriptVerifyForkID,
		forkIDTestPrevoutAmount); err != nil {
		t.Fatalf("Core accepted BTG witness rejected by script engine: %v", err)
	}
	if err := runForkIDScript(t, bitcoin.raw, StandardVerifyFlags,
		forkIDTestPrevoutAmount); err != nil {
		t.Fatalf("Bitcoin default verification behavior changed: %v", err)
	}

	// Exercise local signature generation and both native and nested P2WPKH
	// witness paths with a disposable key.
	privKey, _ := btcec.PrivKeyFromBytes([]byte{1})
	localKeyHash := btcutil.Hash160(privKey.PubKey().SerializeCompressed())
	localWitnessProgram := append([]byte{OP_0, OP_DATA_20}, localKeyHash...)
	localTx := wire.NewMsgTx(2)
	localTxIn := wire.NewTxIn(&wire.OutPoint{Index: 1}, nil, nil)
	localTxIn.PreviousOutPoint.Hash[0] = 1
	localTx.AddTxIn(localTxIn)
	localTx.AddTxOut(wire.NewTxOut(1, []byte{OP_TRUE}))
	localSigHashes := NewTxSigHashes(localTx,
		NewCannedPrevOutputFetcher(localWitnessProgram, 10_000))
	localSig, err := RawTxInWitnessSignatureForkID(localTx, localSigHashes, 0,
		10_000, localWitnessProgram, SigHashAll|SigHashForkID, privKey)
	if err != nil {
		t.Fatalf("generate local ForkID signature: %v", err)
	}
	if got := localSig[len(localSig)-1]; got != byte(SigHashAll|SigHashForkID) {
		t.Fatalf("local witness suffix = 0x%x, want 0x41", got)
	}
	localTx.TxIn[0].Witness = wire.TxWitness{
		localSig, privKey.PubKey().SerializeCompressed(),
	}
	localFetcher := NewCannedPrevOutputFetcher(localWitnessProgram, 10_000)
	localEngine, err := NewEngine(localWitnessProgram, localTx, 0,
		StandardVerifyFlags|ScriptVerifyForkID, nil, nil, 10_000,
		localFetcher)
	if err != nil {
		t.Fatalf("create native local witness engine: %v", err)
	}
	if err := localEngine.Execute(); err != nil {
		t.Fatalf("execute native local ForkID witness: %v", err)
	}

	nestedTx := localTx.Copy()
	nestedTx.TxIn[0].SignatureScript, err = NewScriptBuilder().
		AddData(localWitnessProgram).Script()
	if err != nil {
		t.Fatalf("create nested witness signature script: %v", err)
	}
	nestedPkScript, err := NewScriptBuilder().AddOp(OP_HASH160).
		AddData(btcutil.Hash160(localWitnessProgram)).AddOp(OP_EQUAL).Script()
	if err != nil {
		t.Fatalf("create nested witness output script: %v", err)
	}
	nestedEngine, err := NewEngine(nestedPkScript, nestedTx, 0,
		StandardVerifyFlags|ScriptVerifyForkID, nil, nil, 10_000,
		localFetcher)
	if err != nil {
		t.Fatalf("create nested local witness engine: %v", err)
	}
	if err := nestedEngine.Execute(); err != nil {
		t.Fatalf("execute nested local ForkID witness: %v", err)
	}
}

func TestBTGForkIDEngineRejectsInvalidSignatures(t *testing.T) {
	vectors := loadForkIDFixtures(t)
	flags := StandardVerifyFlags | ScriptVerifyForkID

	tests := []struct {
		name string
		raw  string
	}{
		{name: "Bitcoin digest and suffix", raw: vectors["bitcoin_all"].raw},
		{name: "wrong fork number", raw: vectors["wrong_fork_number"].raw},
		{name: "wrong amount", raw: vectors["wrong_amount"].raw},
		{name: "wrong script", raw: vectors["wrong_script"].raw},
		{name: "wrong key", raw: vectors["wrong_key"].raw},
		{name: "altered output", raw: vectors["altered_output"].raw},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if err := runForkIDScript(t, test.raw, flags,
				forkIDTestPrevoutAmount); err == nil {

				t.Fatal("script engine accepted invalid ForkID witness")
			}
		})
	}

	// The signature is cryptographically valid under the BTG digest, but the
	// engine must reject it when the witness suffix omits the ForkID bit.
	btgTx := decodeForkIDTx(t, vectors["btg_all"].raw)
	btgTx.TxIn[0].Witness[0][len(btgTx.TxIn[0].Witness[0])-1] =
		byte(SigHashAll)
	var rawBTG bytes.Buffer
	if err := btgTx.Serialize(&rawBTG); err != nil {
		t.Fatalf("serialize missing-suffix transaction: %v", err)
	}
	if err := runForkIDScript(t, hex.EncodeToString(rawBTG.Bytes()), flags,
		forkIDTestPrevoutAmount); !IsErrorCode(err, ErrInvalidSigHashType) {
		t.Fatalf("missing ForkID suffix error = %v, want ErrInvalidSigHashType",
			err)
	}

	// ForkID is opt-in: Bitcoin strict encoding still rejects the 0x41 hash
	// type, while the explicit BTG mode accepts it.
	if err := runForkIDScript(t, vectors["btg_all"].raw,
		StandardVerifyFlags, forkIDTestPrevoutAmount); !IsErrorCode(err,
		ErrInvalidSigHashType) {

		t.Fatalf("Bitcoin flags accepted ForkID signature, error = %v", err)
	}
	if err := runForkIDScript(t, vectors["bitcoin_all"].raw, flags,
		forkIDTestPrevoutAmount); !IsErrorCode(err, ErrInvalidSigHashType) {

		t.Fatalf("BTG flags did not reject missing ForkID bit, error = %v", err)
	}
}

func TestBTGForkIDRequiresExplicitSigningAndRejectsLegacyVM(t *testing.T) {
	tx := &wire.MsgTx{
		Version: 2,
		TxIn: []*wire.TxIn{{
			PreviousOutPoint: wire.OutPoint{Index: 1},
			Sequence:         wire.MaxTxInSequenceNum,
		}},
		TxOut: []*wire.TxOut{{Value: 1, PkScript: []byte{OP_TRUE}}},
	}
	key, _ := btcec.PrivKeyFromBytes([]byte{1})

	// Generic Bitcoin APIs retain undefined hash-type-bit behavior. BTG callers
	// opt into the amount-aware extension through the explicitly named APIs.
	if _, err := CalcSignatureHash([]byte{OP_TRUE},
		SigHashAll|SigHashForkID, tx, 0); err != nil {
		t.Fatalf("generic Bitcoin CalcSignatureHash changed: %v", err)
	}
	if _, err := RawTxInSignature(tx, 0, []byte{OP_TRUE},
		SigHashAll|SigHashForkID, key); err != nil {
		t.Fatalf("generic Bitcoin RawTxInSignature changed: %v", err)
	}
	hashes := NewTxSigHashes(tx, NewCannedPrevOutputFetcher(
		[]byte{OP_0}, 1))
	if _, err := CalcWitnessSigHashForkID([]byte{OP_TRUE}, hashes,
		SigHashAll, tx, 0, 1); !IsErrorCode(err, ErrInvalidSigHashType) {
		t.Fatalf("explicit ForkID API without bit error = %v, want ErrInvalidSigHashType", err)
	}

	// A BTG ForkID flag on an amount-less legacy P2PKH verification path must
	// fail explicitly rather than falling back to a Bitcoin legacy digest.
	legacyOutput, err := NewScriptBuilder().AddOp(OP_DUP).AddOp(OP_HASH160).
		AddData(btcutil.Hash160(key.PubKey().SerializeCompressed())).
		AddOp(OP_EQUALVERIFY).AddOp(OP_CHECKSIG).Script()
	if err != nil {
		t.Fatalf("create legacy output script: %v", err)
	}
	legacyTx := tx.Copy()
	legacySig := append(make([]byte, 70), byte(SigHashAll|SigHashForkID))
	legacySigScript, err := NewScriptBuilder().AddData(
		legacySig).AddData(key.PubKey().SerializeCompressed()).Script()
	if err != nil {
		t.Fatalf("create legacy signature script: %v", err)
	}
	legacyTx.TxIn[0].SignatureScript = legacySigScript
	engine, err := NewEngine(legacyOutput, legacyTx, 0,
		ScriptVerifyForkID, nil, nil, 0, nil)
	if err != nil {
		t.Fatalf("create legacy engine: %v", err)
	}
	if err := engine.Execute(); !IsErrorCode(err,
		ErrInvalidSigHashType) {

		t.Fatalf("legacy BTG engine error = %v, want ErrInvalidSigHashType",
			err)
	}

	// Empty signatures normally push false and allow OP_NOT to turn that
	// into success. The BTG mode must reject the unsupported legacy execution
	// mode before the empty-signature shortcut can bypass its version guard.
	legacyEmptySigOutput, err := NewScriptBuilder().
		AddOp(OP_CHECKSIG).AddOp(OP_NOT).Script()
	if err != nil {
		t.Fatalf("create legacy empty-signature output script: %v", err)
	}
	legacyEmptyTx := tx.Copy()
	legacyEmptySigScript, err := NewScriptBuilder().AddData(nil).
		AddData(key.PubKey().SerializeCompressed()).Script()
	if err != nil {
		t.Fatalf("create legacy empty signature script: %v", err)
	}
	legacyEmptyTx.TxIn[0].SignatureScript = legacyEmptySigScript
	engine, err = NewEngine(legacyEmptySigOutput, legacyEmptyTx, 0,
		ScriptVerifyForkID, nil, nil, 0, nil)
	if err != nil {
		t.Fatalf("create legacy empty-signature engine: %v", err)
	}
	if err := engine.Execute(); !IsErrorCode(err, ErrInvalidSigHashType) {
		t.Fatalf("legacy empty-signature BTG engine error = %v, want ErrInvalidSigHashType",
			err)
	}

	// CHECKMULTISIG has a separate verifier path from CHECKSIG. Keep it from
	// reaching the amount-less legacy digest as well.
	legacyMultiSig, err := NewScriptBuilder().AddOp(OP_1).
		AddData(key.PubKey().SerializeCompressed()).AddOp(OP_1).
		AddOp(OP_CHECKMULTISIG).Script()
	if err != nil {
		t.Fatalf("create legacy multisig script: %v", err)
	}
	legacyMultiTx := tx.Copy()
	legacyMultiSigBytes := append(make([]byte, 70),
		byte(SigHashAll|SigHashForkID))
	legacyMultiSigScript, err := NewScriptBuilder().
		AddOp(OP_0).AddData(legacyMultiSigBytes).Script()
	if err != nil {
		t.Fatalf("create legacy multisig signature script: %v", err)
	}
	legacyMultiTx.TxIn[0].SignatureScript = legacyMultiSigScript
	engine, err = NewEngine(legacyMultiSig, legacyMultiTx, 0,
		ScriptVerifyForkID, nil, nil, 0, nil)
	if err != nil {
		t.Fatalf("create legacy multisig engine: %v", err)
	}
	if err := engine.Execute(); !IsErrorCode(err,
		ErrInvalidSigHashType) {

		t.Fatalf("legacy multisig BTG engine error = %v, want ErrInvalidSigHashType",
			err)
	}
}

func TestBTGForkIDSigningArguments(t *testing.T) {
	tx := wire.NewMsgTx(2)
	tx.AddTxIn(wire.NewTxIn(&wire.OutPoint{}, nil, nil))
	tx.AddTxOut(wire.NewTxOut(1, []byte{OP_TRUE}))
	key, _ := btcec.PrivKeyFromBytes([]byte{1})
	script := []byte{OP_TRUE}
	cache := NewTxSigHashes(tx, NewCannedPrevOutputFetcher(script, 2))
	const valid = SigHashAll | SigHashForkID
	for _, idx := range []int{-1, len(tx.TxIn)} {
		if _, err := RawTxInWitnessSignatureForkID(tx, cache, idx, 2,
			script, valid, key); err == nil {
			t.Fatalf("accepted input index %d", idx)
		}
	}
	if _, err := RawTxInWitnessSignatureForkID(tx, cache, 0, 2,
		script, valid|0x100, key); !IsErrorCode(err, ErrInvalidSigHashType) {
		t.Fatalf("unencodable ForkID hash type: %v", err)
	}
}

func TestSigHashSingleSigningRequiresMatchingOutput(t *testing.T) {
	tx := &wire.MsgTx{
		Version: 2,
		TxIn: []*wire.TxIn{{
			PreviousOutPoint: wire.OutPoint{Index: 1},
			Sequence:         wire.MaxTxInSequenceNum,
		}},
	}
	key, _ := btcec.PrivKeyFromBytes([]byte{1})
	prevFetcher := NewCannedPrevOutputFetcher([]byte{OP_TRUE}, 1)
	hashes := NewTxSigHashes(tx, prevFetcher)
	const hashType = SigHashSingle | SigHashForkID

	// The consensus digest remains available for verification of historical
	// signatures. Only new signing rejects this uncommitted-output case.
	digest, err := CalcWitnessSigHashForkID([]byte{OP_TRUE}, hashes,
		hashType, tx, 0, 1)
	if err != nil || len(digest) != 32 {
		t.Fatalf("ForkID consensus digest changed: digest length %d, error %v",
			len(digest), err)
	}

	if _, err := RawTxInWitnessSignatureForkID(tx, hashes, 0, 1,
		[]byte{OP_TRUE}, hashType, key); !IsErrorCode(err, ErrInvalidSigHashSingleIndex) {
		t.Fatalf("ForkID signer error = %v, want ErrInvalidSigHashSingleIndex", err)
	}
	if _, err := RawTxInWitnessSignature(tx, hashes, 0, 1,
		[]byte{OP_TRUE}, SigHashSingle, key); !IsErrorCode(err, ErrInvalidSigHashSingleIndex) {
		t.Fatalf("SegWit signer error = %v, want ErrInvalidSigHashSingleIndex", err)
	}
	if _, err := RawTxInSignature(tx, 0, []byte{OP_TRUE},
		SigHashSingle, key); !IsErrorCode(err, ErrInvalidSigHashSingleIndex) {
		t.Fatalf("legacy signer error = %v, want ErrInvalidSigHashSingleIndex", err)
	}
}

func TestBTGForkIDScriptCodeMutationChangesDigest(t *testing.T) {
	vector := loadForkIDFixtures(t)["btg_all"]
	witnessProgram, scriptCode := forkIDTestPkScripts(t)
	tx := decodeForkIDTx(t, vector.raw)
	fetcher := NewCannedPrevOutputFetcher(witnessProgram,
		forkIDTestPrevoutAmount)
	hashes := NewTxSigHashes(tx, fetcher)
	correct, err := CalcWitnessSigHashForkID(scriptCode, hashes,
		SigHashAll|SigHashForkID, tx, 0, forkIDTestPrevoutAmount)
	if err != nil {
		t.Fatal(err)
	}

	wrongScript := []byte{OP_TRUE}
	wrong, err := CalcWitnessSigHashForkID(wrongScript, hashes,
		SigHashAll|SigHashForkID, tx, 0, forkIDTestPrevoutAmount)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(correct, wrong) {
		t.Fatal("scriptCode mutation did not change digest")
	}

	wrongAmount, err := CalcWitnessSigHashForkID(scriptCode, hashes,
		SigHashAll|SigHashForkID, tx, 0, forkIDTestPrevoutAmount+1)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(correct, wrongAmount) {
		t.Fatal("amount mutation did not change digest despite cache reuse")
	}

	alteredOutput := tx.Copy()
	alteredOutput.TxOut[0].Value++
	alteredDigest, err := CalcWitnessSigHashForkID(scriptCode,
		NewTxSigHashes(alteredOutput, fetcher), SigHashAll|SigHashForkID,
		alteredOutput, 0, forkIDTestPrevoutAmount)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(correct, alteredDigest) {
		t.Fatal("output mutation did not change digest")
	}
}

func mustParsePubKey(t *testing.T, encoded string) *btcec.PublicKey {
	t.Helper()
	serialized, err := hex.DecodeString(encoded)
	if err != nil {
		t.Fatal(err)
	}
	key, err := btcec.ParsePubKey(serialized)
	if err != nil {
		t.Fatal(err)
	}
	return key
}
