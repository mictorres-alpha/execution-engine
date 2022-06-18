package abi

import (
	"math/big"
	"strings"
	"testing"
)

func TestEncodeUint256(t *testing.T) {
	tests := []struct {
		input    *big.Int
		wantLen  int
	}{
		{big.NewInt(0), 64},
		{big.NewInt(1), 64},
		{big.NewInt(255), 64},
		{nil, 64},
	}

	for _, tt := range tests {
		got := EncodeUint256(tt.input)
		if len(got) != tt.wantLen {
			t.Errorf("EncodeUint256(%v) len = %d, want %d", tt.input, len(got), tt.wantLen)
		}
	}
}

func TestEncodeAddress(t *testing.T) {
	addr := "0xC02aaA39b223FE8D0A0e5C4F27eAD9083C756Cc2"
	got := EncodeAddress(addr)
	if len(got) != 64 {
		t.Errorf("expected len 64, got %d", len(got))
	}
	if !strings.HasSuffix(got, "c02aaa39b223fe8d0a0e5c4f27ead9083c756cc2") {
		t.Errorf("address not properly padded: %s", got)
	}
}

func TestDecodeUint256(t *testing.T) {
	encoded := EncodeUint256(big.NewInt(42))
	decoded := DecodeUint256(encoded)
	if decoded.Int64() != 42 {
		t.Errorf("expected 42, got %d", decoded.Int64())
	}
}

func TestDecodeAddress(t *testing.T) {
	addr := "0xc02aaa39b223fe8d0a0e5c4f27ead9083c756cc2"
	encoded := EncodeAddress(addr)
	decoded := DecodeAddress(encoded)
	if !strings.EqualFold(decoded, addr) {
		t.Errorf("expected %s, got %s", addr, decoded)
	}
}

func TestDecodeInt256Positive(t *testing.T) {
	encoded := EncodeUint256(big.NewInt(100))
	decoded := DecodeInt256(encoded)
	if decoded.Int64() != 100 {
		t.Errorf("expected 100, got %d", decoded.Int64())
	}
}

func TestDecodeInt256Negative(t *testing.T) {
	neg := new(big.Int).Sub(
		new(big.Int).Lsh(big.NewInt(1), 256),
		big.NewInt(1),
	)
	encoded := EncodeUint256(neg)
	decoded := DecodeInt256(encoded)
	if decoded.Int64() != -1 {
		t.Errorf("expected -1, got %d", decoded.Int64())
	}
}

func TestPackCall(t *testing.T) {
	result := PackCall("0x38ed1739", EncodeUint256(big.NewInt(100)))
	if !strings.HasPrefix(result, "0x38ed1739") {
		t.Errorf("unexpected prefix: %s", result[:10])
	}
	if len(result) != 2+8+64 {
		t.Errorf("unexpected length: %d", len(result))
	}
}

func TestEncodeBool(t *testing.T) {
	trueVal := EncodeBool(true)
	falseVal := EncodeBool(false)

	if DecodeUint256(trueVal).Int64() != 1 {
		t.Error("true should encode as 1")
	}
	if DecodeUint256(falseVal).Int64() != 0 {
		t.Error("false should encode as 0")
	}
}

func TestEncodeSwapExactTokensForTokens(t *testing.T) {
	result := EncodeSwapExactTokensForTokens(
		big.NewInt(1000),
		big.NewInt(900),
		[]string{
			"0xC02aaA39b223FE8D0A0e5C4F27eAD9083C756Cc2",
			"0xA0b86991c6218b36c1d19D4a2e9Eb0cE3606eB48",
		},
		"0x1111111111111111111111111111111111111111",
		big.NewInt(999999999),
	)

	if !strings.HasPrefix(result, "0x38ed1739") {
		t.Errorf("wrong selector: %s", result[:10])
	}
}

func TestEncodeExactInputSingle(t *testing.T) {
	result := EncodeExactInputSingle(
		"0xC02aaA39b223FE8D0A0e5C4F27eAD9083C756Cc2",
		"0xA0b86991c6218b36c1d19D4a2e9Eb0cE3606eB48",
		3000,
		"0x1111111111111111111111111111111111111111",
		big.NewInt(1e18),
		big.NewInt(0),
		nil,
	)

	if !strings.HasPrefix(result, "0x04e45aaf") {
		t.Errorf("wrong selector: %s", result[:10])
	}
}
