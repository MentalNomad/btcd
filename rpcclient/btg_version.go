package rpcclient

import (
	"fmt"
	"strings"
)

// btgCore21Version describes only the pinned BTG Core 0.21.3 RPC contract.
// Its product string is not /Satoshi:, and its RPC capabilities must not be
// inferred by ordering that string against Bitcoin release strings.
type btgCore21Version struct{}

func (btgCore21Version) String() string                    { return "BTG Core 0.21.3" }
func (btgCore21Version) SupportUnifiedSoftForks() bool     { return true }
func (btgCore21Version) SupportTestMempoolAccept() bool    { return true }
func (btgCore21Version) SupportGetTxSpendingPrevOut() bool { return false }

func parseBTGCoreVersion(version int32, subversion string) (BackendVersion, error) {
	if version != 210300 || !strings.HasPrefix(subversion, "/Bitcoin Gold:") {
		return nil, fmt.Errorf("unsupported BTG candidate RPC version %d (%s)", version, subversion)
	}
	return btgCore21Version{}, nil
}
