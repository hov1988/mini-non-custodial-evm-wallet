package wallet

import (
	"encoding/hex"
	"strings"

	"github.com/ethereum/go-ethereum/crypto"
)

func SignPersonalMessage(privateKeyHex string, message string) (string, error) {
	w, err := FromPrivateKeyHex(privateKeyHex)
	if err != nil {
		return "", err
	}

	pkBytes, _ := hex.DecodeString(strings.TrimPrefix(w.PrivateKeyHex, "0x"))
	pk, err := crypto.ToECDSA(pkBytes)
	if err != nil {
		return "", err
	}

	hash := crypto.Keccak256Hash(
		[]byte("\x19Ethereum Signed Message:\n" + itoa(len(message)) + message),
	)

	sig, err := crypto.Sign(hash.Bytes(), pk)
	if err != nil {
		return "", err
	}

	// Convert V from 0/1 to 27/28 (common for many tools)
	sig[64] += 27

	return "0x" + hex.EncodeToString(sig), nil
}

// small int-to-string helper (avoid strconv for one tiny usage)
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [32]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}
