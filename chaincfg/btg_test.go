package chaincfg_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/btcsuite/btcd/btcutil"
	"github.com/btcsuite/btcd/btcutil/hdkeychain"
	"github.com/btcsuite/btcd/chaincfg"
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
