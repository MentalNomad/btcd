package chaincfg

// BTGRegressionNetParams describes the selected Core-backed private regtest.
// These wallet/backend parameters do not implement BTG full-node consensus or
// qualify a standalone btcd/Neutrino backend. Shared genesis/magic are historical
// properties and must not be used as sufficient Bitcoin/BTG realm separation.
var BTGRegressionNetParams = btgRegressionParams()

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
	// BTG regtest shares Bitcoin's P2P magic and legacy/BIP32 prefixes.
	// Register only the additional address HRP, without replacing the
	// registered Bitcoin network or inventing another public chain identity.
	bech32SegwitPrefixes[BTGRegressionNetParams.Bech32HRPSegwit+"1"] = struct{}{}
}
