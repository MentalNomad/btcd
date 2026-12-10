package chaincfg_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/btcsuite/btcd/btcutil"
	"github.com/btcsuite/btcd/btcutil/hdkeychain"
	"github.com/btcsuite/btcd/chaincfg"
	"github.com/btcsuite/btcd/wire"
)

func TestBTGRegtestWalletIdentity(t *testing.T) {
	btg := &chaincfg.BTGRegressionNetParams
	bitcoin := &chaincfg.RegressionNetParams
	if btg.BTGActivationHeight == nil || *btg.BTGActivationHeight != 2000 ||
		bitcoin.BTGActivationHeight != nil || bitcoin.Bech32HRPSegwit != "bcrt" {

		t.Fatal("BTG context changed Bitcoin defaults")
	}
	if btg.GenesisHash == nil || *btg.GenesisHash != *bitcoin.GenesisHash || btg.Net != bitcoin.Net {
		t.Fatal("historical regtest identity changed")
	}
	if btg.HDCoinType != 1 || len(btg.DNSSeeds) != 0 || btg.CoinbaseMaturity != 100 {
		t.Fatal("selected Core regtest parameters differ")
	}
	for _, witnessScript := range []bool{false, true} {
		var address btcutil.Address
		var err error
		if witnessScript {
			address, err = btcutil.NewAddressWitnessScriptHash(bytes.Repeat([]byte{1}, 32), btg)
		} else {
			address, err = btcutil.NewAddressWitnessPubKeyHash(bytes.Repeat([]byte{2}, 20), btg)
		}
		if err != nil {
			t.Fatal(err)
		}
		if !strings.HasPrefix(address.EncodeAddress(), "btgrt1q") ||
			!address.IsForNet(btg) || address.IsForNet(bitcoin) {

			t.Fatal("BTG SegWit realm not distinguished")
		}
		decoded, err := btcutil.DecodeAddress(address.EncodeAddress(), btg)
		if err != nil || !decoded.IsForNet(btg) || decoded.IsForNet(bitcoin) {
			t.Fatalf("BTG address failed network-aware decode: %v", err)
		}
	}
	// Regtest intentionally preserves test-coin BIP32 derivation. The same
	// public seed/path must produce the same key, despite the separate HRP.
	seed := bytes.Repeat([]byte{0x31}, 32) // public disposable test vector
	btgMaster, err := hdkeychain.NewMaster(seed, btg)
	if err != nil {
		t.Fatal(err)
	}
	btcMaster, err := hdkeychain.NewMaster(seed, bitcoin)
	if err != nil {
		t.Fatal(err)
	}
	path := []uint32{hdkeychain.HardenedKeyStart + 84,
		hdkeychain.HardenedKeyStart + 1, hdkeychain.HardenedKeyStart, 0, 7}
	for _, child := range path {
		btgMaster, err = btgMaster.Derive(child)
		if err != nil {
			t.Fatal(err)
		}
		btcMaster, err = btcMaster.Derive(child)
		if err != nil {
			t.Fatal(err)
		}
	}
	btgPub, err := btgMaster.ECPubKey()
	if err != nil {
		t.Fatal(err)
	}
	btcPub, err := btcMaster.ECPubKey()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(btgPub.SerializeCompressed(), btcPub.SerializeCompressed()) {
		t.Fatal("regtest derivation changed")
	}
}

func TestBTGMainnetWalletIdentity(t *testing.T) {
	btg := &chaincfg.BTGMainNetParams
	bitcoin := &chaincfg.MainNetParams
	if btg.Name != "btg-mainnet" || btg.Net != wire.BTGMainNet ||
		btg.DefaultPort != "8338" || btg.BTGActivationHeight == nil ||
		*btg.BTGActivationHeight != 491407 {
		t.Fatal("BTG mainnet identity or Core activation height changed")
	}
	if btg.Bech32HRPSegwit != "btg" || btg.PubKeyHashAddrID != 38 ||
		btg.ScriptHashAddrID != 23 || btg.PrivateKeyID != bitcoin.PrivateKeyID ||
		btg.HDPublicKeyID != bitcoin.HDPublicKeyID || btg.HDPrivateKeyID != bitcoin.HDPrivateKeyID ||
		btg.HDCoinType != 156 {
		t.Fatal("BTG mainnet address or key versions differ from Core")
	}
	if btg.GenesisHash != bitcoin.GenesisHash {
		t.Fatal("BTG Core mainnet genesis identity changed")
	}
	if len(btg.DNSSeeds) != 0 || len(btg.Checkpoints) != 0 {
		t.Fatal("Core-backed BTG params enabled inherited Bitcoin peer discovery or checkpoints")
	}

	pkh, err := btcutil.NewAddressPubKeyHash(bytes.Repeat([]byte{1}, 20), btg)
	if err != nil {
		t.Fatal(err)
	}
	sh, err := btcutil.NewAddressScriptHashFromHash(bytes.Repeat([]byte{2}, 20), btg)
	if err != nil {
		t.Fatal(err)
	}
	wpkh, err := btcutil.NewAddressWitnessPubKeyHash(bytes.Repeat([]byte{3}, 20), btg)
	if err != nil {
		t.Fatal(err)
	}
	addresses := []struct {
		address btcutil.Address
		prefix  string
	}{
		{address: pkh, prefix: "G"},
		{address: sh, prefix: "A"},
		{address: wpkh, prefix: "btg1q"},
	}
	for _, tc := range addresses {
		encoded := tc.address.EncodeAddress()
		if !strings.HasPrefix(encoded, tc.prefix) || !tc.address.IsForNet(btg) || tc.address.IsForNet(bitcoin) {
			t.Fatalf("BTG address %q has incorrect network identity", encoded)
		}
		decoded, err := btcutil.DecodeAddress(encoded, btg)
		if err != nil || !decoded.IsForNet(btg) {
			t.Fatalf("BTG address %q did not decode with BTG params: %v", encoded, err)
		}
	}

	// Creating BTG params must not mutate Bitcoin's registered defaults.
	if bitcoin.Name != "mainnet" || bitcoin.Net == btg.Net ||
		bitcoin.Bech32HRPSegwit != "bc" || bitcoin.PubKeyHashAddrID != 0 {
		t.Fatal("BTG mainnet params changed Bitcoin defaults")
	}
}
