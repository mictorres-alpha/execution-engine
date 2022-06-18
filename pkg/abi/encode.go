package abi

import (
	"encoding/hex"
	"fmt"
	"math/big"
	"strings"
)

func EncodeUint256(val *big.Int) string {
	if val == nil {
		return strings.Repeat("0", 64)
	}
	b := val.Bytes()
	padded := make([]byte, 32)
	copy(padded[32-len(b):], b)
	return hex.EncodeToString(padded)
}

func EncodeAddress(addr string) string {
	clean := strings.TrimPrefix(strings.ToLower(addr), "0x")
	if len(clean) > 40 {
		clean = clean[len(clean)-40:]
	}
	return fmt.Sprintf("%064s", clean)
}

func EncodeBool(val bool) string {
	if val {
		return EncodeUint256(big.NewInt(1))
	}
	return EncodeUint256(big.NewInt(0))
}

func EncodeBytes32(data []byte) string {
	padded := make([]byte, 32)
	copy(padded, data)
	return hex.EncodeToString(padded)
}

func DecodeUint256(hexData string) *big.Int {
	clean := strings.TrimPrefix(hexData, "0x")
	if len(clean) > 64 {
		clean = clean[len(clean)-64:]
	}
	n := new(big.Int)
	n.SetString(clean, 16)
	return n
}

func DecodeAddress(hexData string) string {
	clean := strings.TrimPrefix(hexData, "0x")
	if len(clean) >= 40 {
		return "0x" + clean[len(clean)-40:]
	}
	return "0x" + clean
}

func DecodeInt256(hexData string) *big.Int {
	val := DecodeUint256(hexData)
	maxPos := new(big.Int).Lsh(big.NewInt(1), 255)
	if val.Cmp(maxPos) >= 0 {
		mod := new(big.Int).Lsh(big.NewInt(1), 256)
		val.Sub(val, mod)
	}
	return val
}

func PackCall(selector string, args ...string) string {
	data := strings.TrimPrefix(selector, "0x")
	for _, arg := range args {
		data += strings.TrimPrefix(arg, "0x")
	}
	return "0x" + data
}

func FunctionSelector(sig string) string {
	// For production use keccak256 — here we just take the first 4 bytes
	// of a pre-computed hash. Real implementation needs crypto/sha3.
	return "0x00000000"
}

func EncodeSwapExactTokensForTokens(
	amountIn *big.Int,
	amountOutMin *big.Int,
	path []string,
	to string,
	deadline *big.Int,
) string {
	selector := "0x38ed1739"
	data := strings.TrimPrefix(selector, "0x")
	data += EncodeUint256(amountIn)
	data += EncodeUint256(amountOutMin)

	// offset for path array (5 * 32 = 160 = 0xa0)
	data += EncodeUint256(big.NewInt(160))
	data += EncodeAddress(to)
	data += EncodeUint256(deadline)

	// path array
	data += EncodeUint256(big.NewInt(int64(len(path))))
	for _, addr := range path {
		data += EncodeAddress(addr)
	}

	return "0x" + data
}

func EncodeExactInputSingle(
	tokenIn string,
	tokenOut string,
	fee int,
	recipient string,
	amountIn *big.Int,
	amountOutMin *big.Int,
	sqrtPriceLimitX96 *big.Int,
) string {
	selector := "0x04e45aaf"
	data := strings.TrimPrefix(selector, "0x")
	data += EncodeAddress(tokenIn)
	data += EncodeAddress(tokenOut)
	data += EncodeUint256(big.NewInt(int64(fee)))
	data += EncodeAddress(recipient)
	data += EncodeUint256(amountIn)
	data += EncodeUint256(amountOutMin)
	if sqrtPriceLimitX96 != nil {
		data += EncodeUint256(sqrtPriceLimitX96)
	} else {
		data += EncodeUint256(big.NewInt(0))
	}
	return "0x" + data
}
