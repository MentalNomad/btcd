# Bitcoin Gold chain libraries for Go

This fork packages the BTG Lightning chain changes for Go
services backed by Bitcoin Gold Core 0.21.3. It provides BTG address parameters,
extended block and header decoding, and witness-v0 signing with BTG ForkID 79.
Use `chaincfg.BTGMainNetParams` or `chaincfg.BTGRegressionNetParams` explicitly.
Mainnet activation is height 491407 and the default regtest activation is 2000.
BTG Core supplies chain selection and consensus validation.

Keep the `github.com/btcsuite/btcd` package imports in application code.
Use Go module replacements to select the MentalNomad root and btcutil modules.
The companion wallet example pins the published forks and shows how to
follow a deposit through a reorganization and sign a withdrawal.
[Service module and published pins](https://github.com/MentalNomad/btcwallet/tree/6fc20f6dab2371848f76e16f521094f633f093a3/examples/btgservice)

## Build and test the BTG libraries

Run these commands from this checkout with Go 1.26 or later. The nested
btcutil module has its own test suite.

```sh
export GOWORK=off
go build ./chaincfg ./wire ./txscript ./rpcclient
go test -count=1 ./chaincfg ./wire ./txscript ./rpcclient
go test -C btcutil -count=1 ./...
```

Pass the selected parameters' `BTGActivationHeight` to
`rpcclient.ConnConfig`. For raw Core blocks, call
`msg.DeserializeBTG(reader, *params.BTGActivationHeight)` before wrapping
the decoded message with `btcutil.NewBlock(&msg)`. A BTG header uses its
extended encoding on both sides of activation. The cache and transaction
locations account for that size.

These tests cover serialization, signing and wallet parameters. The
companion Core test checks identity at isolated mainnet genesis and exercises
deposits and withdrawals on regtest. Core performs consensus validation.

This branch descends from the Lightning adapter at `3fc01650` on btcd
`1c55c7c1`. Upstream v0.27.0 moved the wire, script and chain configuration
packages to new major-version module paths. This branch retains the original
types used by the wallet. Backports include the BIP32 invalid-child check,
empty P2WSH witness handling, and rejection of signing requests that specify
`SIGHASH_SINGLE` without a corresponding output, including ForkID requests.
[Upstream release](https://github.com/btcsuite/btcd/releases/tag/v0.27.0) · [BIP32 change](https://github.com/btcsuite/btcd/commit/a812314040a70b206c181ff0c11cead89c407a76) · [Signing change](https://github.com/btcsuite/btcd/commit/99944777)

This review also brings in WIF range validation and preserves the caller's
transaction during mempool checks. Nearest-satoshi rounding follows the
subsequent upstream correction. [WIF validation](https://github.com/btcsuite/btcd/commit/b23f560a) · [Mempool check](https://github.com/btcsuite/btcd/commit/81d3555d) · [Rounding](https://github.com/btcsuite/btcd/commit/602e9292c9775be14b3dbc75b988f27ec702a9c0)

For services using Core polling, the HTTP client cancels in-flight requests
on shutdown. Batch requests that remain queued or arrive after shutdown
return `rpcclient.ErrClientShutdown`. The wallet can then finish a pending
mempool poll without waiting indefinitely for a discarded response.
[Upstream cancellation](https://github.com/btcsuite/btcd/commit/5b189f5f) · [Batch failure handling](https://github.com/btcsuite/btcd/commit/fac1a225)

## Upstream btcd

[![Build Status](https://github.com/btcsuite/btcd/workflows/Build%20and%20Test/badge.svg)](https://github.com/btcsuite/btcd/actions)
[![Coverage Status](https://coveralls.io/repos/github/btcsuite/btcd/badge.svg?branch=master)](https://coveralls.io/github/btcsuite/btcd?branch=master)
[![ISC License](https://img.shields.io/badge/license-ISC-blue.svg)](http://copyfree.org)
[![GoDoc](https://img.shields.io/badge/godoc-reference-blue.svg)](https://pkg.go.dev/github.com/btcsuite/btcd)

btcd is an alternative full node bitcoin implementation written in Go (golang).

This project is currently under active development and is in a Beta state.  It
is extremely stable and has been in production use since October 2013.

It properly downloads, validates, and serves the block chain using the exact
rules (including consensus bugs) for block acceptance as Bitcoin Core.  We have
taken great care to avoid btcd causing a fork to the block chain.  It includes a
full block validation testing framework which contains all of the 'official'
block acceptance tests (and some additional ones) that is run on every pull
request to help ensure it properly follows consensus.  Also, it passes all of
the JSON test data in the Bitcoin Core code.

It also properly relays newly mined blocks, maintains a transaction pool, and
relays individual transactions that have not yet made it into a block.  It
ensures all individual transactions admitted to the pool follow the rules
required by the block chain and also includes more strict checks which filter
transactions based on miner requirements ("standard" transactions).

One key difference between btcd and Bitcoin Core is that btcd does *NOT* include
wallet functionality and this was a very intentional design decision.  See the
blog entry [here](https://web.archive.org/web/20171125143919/https://blog.conformal.com/btcd-not-your-moms-bitcoin-daemon)
for more details.  This means you can't actually make or receive payments
directly with btcd.  That functionality is provided by the
[btcwallet](https://github.com/btcsuite/btcwallet) and
[Paymetheus](https://github.com/btcsuite/Paymetheus) (Windows-only) projects
which are both under active development.

## Requirements

The `btg-service` modules require Go 1.26 or newer. CI uses Go 1.27.5.

## Installation

https://github.com/btcsuite/btcd/releases

#### Linux/BSD/MacOSX/POSIX - Build from Source

- Install Go according to the installation instructions here:
  http://golang.org/doc/install

- Ensure Go was installed properly and is a supported version:

```bash
$ go version
$ go env GOROOT GOPATH
```

NOTE: The `GOROOT` and `GOPATH` above must not be the same path.  It is
recommended that `GOPATH` is set to a directory in your home directory such as
`~/goprojects` to avoid write permission issues.  It is also recommended to add
`$GOPATH/bin` to your `PATH` at this point.

- Run the following commands to obtain btcd, all dependencies, and install it:

```bash
$ cd $GOPATH/src/github.com/btcsuite/btcd
$ go install -v . ./cmd/...
```

- btcd (and utilities) will now be installed in ```$GOPATH/bin```.  If you did
  not already add the bin directory to your system path during Go installation,
  we recommend you do so now.

## Updating

#### Linux/BSD/MacOSX/POSIX - Build from Source

- Run the following commands to update btcd, all dependencies, and install it:

```bash
$ cd $GOPATH/src/github.com/btcsuite/btcd
$ git pull
$ go install -v . ./cmd/...
```

## Getting Started

btcd has several configuration options available to tweak how it runs, but all
of the basic operations described in the intro section work with zero
configuration.

#### Linux/BSD/POSIX/Source

```bash
$ ./btcd
```

## IRC

- irc.libera.chat
- channel #btcd
- [webchat](https://web.libera.chat/gamja/?channels=btcd)

## Issue Tracker

The [integrated github issue tracker](https://github.com/btcsuite/btcd/issues)
is used for this project.

## Documentation

The documentation is a work-in-progress.  It is located in the [docs](https://github.com/btcsuite/btcd/tree/master/docs) folder.

## Release Verification

Please see our [documentation on the current build/verification
process](https://github.com/btcsuite/btcd/tree/master/release) for all our
releases for information on how to verify the integrity of published releases
using our reproducible build system.

## License

btcd is licensed under the [copyfree](http://copyfree.org) ISC License.
