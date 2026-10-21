package rpcclient

import "testing"

func TestBTGCoreVersionCapabilities(t *testing.T) {
	version, err := parseBTGCoreVersion(210300, "/Bitcoin Gold:0.21.3/")
	if err != nil || !version.SupportUnifiedSoftForks() || !version.SupportTestMempoolAccept() ||
		version.SupportGetTxSpendingPrevOut() {
		t.Fatalf("selected BTG Core RPC capabilities: %v %v", version, err)
	}
	for _, vector := range []struct {
		version int32
		name    string
	}{
		{210300, "/Satoshi:0.21.3/"}, {220000, "/Bitcoin Gold:22.0.0/"},
		{180000, "/Bitcoin Gold:0.18.0/"}, {210300, ""},
	} {
		if _, err := parseBTGCoreVersion(vector.version, vector.name); err == nil {
			t.Fatalf("accepted unqualified BTG RPC contract: %v", vector)
		}
	}
}
