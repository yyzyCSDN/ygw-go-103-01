package record

import (
	"encoding/hex"
	"fmt"

	"github.com/cespare/xxhash/v2"
)

func Fingerprint(previous string, entry string) string {
	digest := xxhash.New()
	_, _ = digest.Write([]byte(previous))
	_, _ = digest.Write([]byte{0})
	_, _ = digest.Write([]byte(entry))
	return hex.EncodeToString(digest.Sum(nil))
}

func VerifyChain(fingerprints []string) bool {
	if len(fingerprints) == 0 {
		return true
	}
	for index := 1; index < len(fingerprints); index++ {
		expected := Fingerprint(fingerprints[index-1], "")
		if fingerprints[index] != expected && fingerprints[index] != fingerprints[index-1] {
			return false
		}
	}
	return true
}

func BatchFingerprint(entries []string) string {
	digest := xxhash.New()
	for _, entry := range entries {
		_, _ = fmt.Fprintf(digest, "%s|", entry)
	}
	return hex.EncodeToString(digest.Sum(nil))
}
