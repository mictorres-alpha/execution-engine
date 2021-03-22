package rpc

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"sync"
	"time"

	"github.com/mictorres-alpha/execution-engine/internal/types"
)

type Client struct {
	url        string
	httpClient *http.Client
	chain      types.ChainID
	mu         sync.Mutex
	reqID      uint64
}

type rpcRequest struct {
	JSONRPC string        `json:"jsonrpc"`
	Method  string        `json:"method"`
	Params  []interface{} `json:"params"`
	ID      uint64        `json:"id"`
}

type rpcResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      uint64          `json:"id"`
	Result  json.RawMessage `json:"result"`
	Error   *rpcError       `json:"error"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func NewClient(url string, chain types.ChainID) *Client {
	return &Client{
		url: url,
		httpClient: &http.Client{
			Timeout: 15 * time.Second,
		},
		chain: chain,
	}
}

func (c *Client) Chain() types.ChainID {
	return c.chain
}

func (c *Client) call(ctx context.Context, method string, params []interface{}) (json.RawMessage, error) {
	c.mu.Lock()
	c.reqID++
	id := c.reqID
	c.mu.Unlock()

	req := rpcRequest{
		JSONRPC: "2.0",
		Method:  method,
		Params:  params,
		ID:      id,
	}

	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", c.url, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("http request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	var rpcResp rpcResponse
	if err := json.Unmarshal(respBody, &rpcResp); err != nil {
		return nil, fmt.Errorf("unmarshal response: %w", err)
	}

	if rpcResp.Error != nil {
		return nil, fmt.Errorf("rpc error %d: %s", rpcResp.Error.Code, rpcResp.Error.Message)
	}

	return rpcResp.Result, nil
}

func (c *Client) BlockNumber(ctx context.Context) (uint64, error) {
	result, err := c.call(ctx, "eth_blockNumber", nil)
	if err != nil {
		return 0, err
	}

	var hexBlock string
	if err := json.Unmarshal(result, &hexBlock); err != nil {
		return 0, err
	}

	block := new(big.Int)
	block.SetString(hexBlock[2:], 16)
	return block.Uint64(), nil
}

func (c *Client) GasPrice(ctx context.Context) (*big.Int, error) {
	result, err := c.call(ctx, "eth_gasPrice", nil)
	if err != nil {
		return nil, err
	}

	var hexPrice string
	if err := json.Unmarshal(result, &hexPrice); err != nil {
		return nil, err
	}

	price := new(big.Int)
	price.SetString(hexPrice[2:], 16)
	return price, nil
}

func (c *Client) GetBalance(ctx context.Context, address string) (*big.Int, error) {
	result, err := c.call(ctx, "eth_getBalance", []interface{}{address, "latest"})
	if err != nil {
		return nil, err
	}

	var hexBal string
	if err := json.Unmarshal(result, &hexBal); err != nil {
		return nil, err
	}

	bal := new(big.Int)
	bal.SetString(hexBal[2:], 16)
	return bal, nil
}

func (c *Client) Nonce(ctx context.Context, address string) (uint64, error) {
	result, err := c.call(ctx, "eth_getTransactionCount", []interface{}{address, "pending"})
	if err != nil {
		return 0, err
	}

	var hexNonce string
	if err := json.Unmarshal(result, &hexNonce); err != nil {
		return 0, err
	}

	nonce := new(big.Int)
	nonce.SetString(hexNonce[2:], 16)
	return nonce.Uint64(), nil
}

func (c *Client) SendRawTx(ctx context.Context, signedTx string) (string, error) {
	result, err := c.call(ctx, "eth_sendRawTransaction", []interface{}{signedTx})
	if err != nil {
		return "", err
	}

	var txHash string
	if err := json.Unmarshal(result, &txHash); err != nil {
		return "", err
	}
	return txHash, nil
}

func (c *Client) CallContract(ctx context.Context, to string, data string) (string, error) {
	callObj := map[string]string{
		"to":   to,
		"data": data,
	}
	result, err := c.call(ctx, "eth_call", []interface{}{callObj, "latest"})
	if err != nil {
		return "", err
	}

	var hexResult string
	if err := json.Unmarshal(result, &hexResult); err != nil {
		return "", err
	}
	return hexResult, nil
}

func (c *Client) GetTxReceipt(ctx context.Context, txHash string) (map[string]interface{}, error) {
	result, err := c.call(ctx, "eth_getTransactionReceipt", []interface{}{txHash})
	if err != nil {
		return nil, err
	}

	var receipt map[string]interface{}
	if err := json.Unmarshal(result, &receipt); err != nil {
		return nil, err
	}
	return receipt, nil
}

func (c *Client) EstimateGas(ctx context.Context, from, to, data string, value *big.Int) (uint64, error) {
	callObj := map[string]string{
		"from": from,
		"to":   to,
		"data": data,
	}
	if value != nil && value.Sign() > 0 {
		callObj["value"] = "0x" + value.Text(16)
	}

	result, err := c.call(ctx, "eth_estimateGas", []interface{}{callObj})
	if err != nil {
		return 0, err
	}

	var hexGas string
	if err := json.Unmarshal(result, &hexGas); err != nil {
		return 0, err
	}

	gas := new(big.Int)
	gas.SetString(hexGas[2:], 16)
	return gas.Uint64(), nil
}

func (c *Client) FeeHistory(ctx context.Context, blockCount int, percentiles []float64) (*FeeHistoryResult, error) {
	hexCount := fmt.Sprintf("0x%x", blockCount)
	result, err := c.call(ctx, "eth_feeHistory", []interface{}{hexCount, "latest", percentiles})
	if err != nil {
		return nil, err
	}

	var feeHist FeeHistoryResult
	if err := json.Unmarshal(result, &feeHist); err != nil {
		return nil, err
	}
	return &feeHist, nil
}

type FeeHistoryResult struct {
	BaseFeePerGas []string   `json:"baseFeePerGas"`
	GasUsedRatio  []float64  `json:"gasUsedRatio"`
	Reward        [][]string `json:"reward"`
}
