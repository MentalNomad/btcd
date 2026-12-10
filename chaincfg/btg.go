package chaincfg

import "github.com/btcsuite/btcd/wire"

// BTGMainNetParams describes Bitcoin Gold mainnet as reported by the pinned
// Bitcoin Gold Core chainparams.cpp. The inherited proof-of-work and other
// Bitcoin consensus fields are not valid BTG full-node parameters. This value
// is for wallet/address selection and Core-backed service adapters only; it
// must not be used to run a standalone btcd consensus backend.
var BTGMainNetParams = btgMainNetParams()

// BTGRegressionNetParams describes the selected Core-backed private regtest.
// These wallet/backend parameters do not implement BTG full-node consensus or
// qualify a standalone btcd/Neutrino backend. Shared genesis/magic are historical
// properties and must not be used as sufficient Bitcoin/BTG realm separation.
var BTGRegressionNetParams = btgRegressionParams()

func btgMainNetParams() Params {
	params := MainNetParams
	activation := uint32(491407)
	params.BTGActivationHeight = &activation
	params.Name = "btg-mainnet"
	params.Net = wire.BTGMainNet
	params.DefaultPort = "8338"
	params.Bech32HRPSegwit = "btg"
	params.PubKeyHashAddrID = 38
	params.ScriptHashAddrID = 23
	params.HDCoinType = 156
	// This is a Core-backed wallet configuration; do not discover peers or
	// inherit Bitcoin checkpoints.
	params.DNSSeeds = nil
	params.Checkpoints = nil
	// BTG Core retains Bitcoin WIF and BIP32 versions on mainnet.
	return params
}

func btgRegressionParams() Params {
	params := RegressionNetParams
	activation := uint32(2000)
	params.BTGActivationHeight = &activation
	params.Bech32HRPSegwit = "btgrt"
	params.BIP0034Height = 500
	params.BIP0065Height = 1351
	params.BIP0066Height = 1251
	params.CoinbaseMaturity = 100
	params.SubsidyReductionInterval = 150
	params.RelayNonStdTxs = false
	params.DNSSeeds = nil
	params.Checkpoints = nil
	params.HDCoinType = 1
	return params
}

func init() {
	// Register the BTG mainnet address prefixes and Bech32 HRP for decoding.
	// Registering parameters does not add BTG consensus support to btcd.
	mustRegister(&BTGMainNetParams)

	// BTG regtest shares Bitcoin's P2P magic and legacy/BIP32 prefixes.
	// Register only the additional address HRP, without replacing the
	// registered Bitcoin network or inventing another public chain identity.
	bech32SegwitPrefixes[BTGRegressionNetParams.Bech32HRPSegwit+"1"] = struct{}{}
}
