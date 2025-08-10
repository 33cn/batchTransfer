package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"strings"
	"time"
)

// BTYClient BTY链客户端
type BTYClient struct {
	RPCURL string
	Client *http.Client
}

// NewBTYClient 创建新的BTY客户端
func NewBTYClient(rpcURL string) *BTYClient {
	return &BTYClient{
		RPCURL: rpcURL,
		Client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// RPCRequest RPC请求结构体
type RPCRequest struct {
	JSONRPC string      `json:"jsonrpc"`
	ID      int32       `json:"id"`
	Method  string      `json:"method"`
	Params  interface{} `json:"params"`
}

// RPCResponse RPC响应结构体
type RPCResponse struct {
	ID     int32       `json:"id"`
	Result interface{} `json:"result"`
	Error  interface{} `json:"error,omitempty"` // 使用interface{}来处理字符串或对象
}

// RPCError RPC错误结构体
type RPCError struct {
	Code    int    `json:"code,omitempty"`
	Message string `json:"message,omitempty"`
}

// AccountInfo 账户信息结构体
type AccountInfo struct {
	Label    string `json:"label"`
	Currency int32  `json:"currency"`
	Balance  int64  `json:"balance"`
	Frozen   int64  `json:"frozen"`
	Addr     string `json:"addr"`
}

// GetAccountsResponse 获取账户响应结构体
type GetAccountsResponse struct {
	Result []AccountInfo `json:"result"`
}

// SendTransactionResponse 发送交易响应结构体
type SendTransactionResponse struct {
	Result string `json:"result"`
}

// callRPC 调用RPC方法
func (c *BTYClient) callRPC(method string, params interface{}) ([]byte, error) {
	request := RPCRequest{
		JSONRPC: "2.0",
		ID:      1,
		Method:  method,
		Params:  params,
	}

	jsonData, err := json.Marshal(request)
	if err != nil {
		return nil, fmt.Errorf("marshal request failed: %v", err)
	}

	resp, err := c.Client.Post(c.RPCURL, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("HTTP request failed: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response body failed: %v", err)
	}

	return body, nil
}

// GetBalance 查询账户余额
func (c *BTYClient) GetBalance(address string) (int64, error) {
	// 使用正确的RPC接口格式
	params := []map[string]interface{}{
		{
			"addresses": []string{address},
			"execer":    "coins",
		},
	}

	body, err := c.callRPC("Chain33.GetBalance", params)
	if err != nil {
		return 0, err
	}

	// 添加调试信息
	fmt.Printf("RPC响应: %s\n", string(body))

	var response RPCResponse
	err = json.Unmarshal(body, &response)
	if err != nil {
		return 0, fmt.Errorf("unmarshal response failed: %v", err)
	}

	if response.Error != nil {
		// 处理错误，可能是字符串或对象
		var errorMsg string
		switch v := response.Error.(type) {
		case string:
			errorMsg = v
		case map[string]interface{}:
			if msg, ok := v["message"].(string); ok {
				errorMsg = msg
			} else {
				errorMsg = "unknown error"
			}
		default:
			errorMsg = "unknown error type"
		}
		return 0, fmt.Errorf("RPC error: %s", errorMsg)
	}

	// 解析结果
	resultBytes, err := json.Marshal(response.Result)
	if err != nil {
		return 0, fmt.Errorf("marshal result failed: %v", err)
	}

	var balanceResults []AccountInfo
	err = json.Unmarshal(resultBytes, &balanceResults)
	if err != nil {
		return 0, fmt.Errorf("unmarshal balance results failed: %v", err)
	}

	// 查找指定地址的余额（忽略大小写）
	for _, balance := range balanceResults {
		if strings.EqualFold(balance.Addr, address) {
			return balance.Balance, nil
		}
	}

	return 0, fmt.Errorf("address %s not found", address)
}

// SendTransaction 发送签名后的交易
func (c *BTYClient) SendTransaction(signedTxData string) (string, error) {
	// 使用正确的RPC接口格式
	params := []map[string]string{
		{"data": signedTxData},
	}

	body, err := c.callRPC("Chain33.SendTransaction", params)
	if err != nil {
		return "", err
	}

	// 添加调试信息
	fmt.Printf("发送交易RPC响应: %s\n", string(body))

	var response RPCResponse
	err = json.Unmarshal(body, &response)
	if err != nil {
		return "", fmt.Errorf("unmarshal response failed: %v", err)
	}

	if response.Error != nil {
		// 处理错误，可能是字符串或对象
		var errorMsg string
		switch v := response.Error.(type) {
		case string:
			errorMsg = v
		case map[string]interface{}:
			if msg, ok := v["message"].(string); ok {
				errorMsg = msg
			} else {
				errorMsg = "unknown error"
			}
		default:
			errorMsg = "unknown error type"
		}
		return "", fmt.Errorf("RPC error: %s", errorMsg)
	}

	// 解析结果 - 根据返回格式，result是一个字符串
	if response.Result == nil {
		return "", fmt.Errorf("empty result")
	}

	// 将result转换为字符串
	var txHash string
	switch v := response.Result.(type) {
	case string:
		txHash = v
	case map[string]interface{}:
		// 如果result是对象，尝试获取其中的字符串值
		if resultStr, ok := v["result"].(string); ok {
			txHash = resultStr
		} else {
			return "", fmt.Errorf("unexpected result format")
		}
	default:
		return "", fmt.Errorf("unexpected result type: %T", response.Result)
	}

	return txHash, nil
}

// FormatBalance 格式化余额显示（将int64转换为float64，考虑8位精度）
func FormatBalance(balance int64) float64 {
	balanceFloat := new(big.Float).SetInt64(balance)
	divisor := new(big.Float).SetFloat64(1e8)
	result := new(big.Float).Quo(balanceFloat, divisor)

	resultFloat, _ := result.Float64()
	return resultFloat
}

// ParseBalance 解析余额（将float64转换为int64，考虑8位精度）
func ParseBalance(balance float64) int64 {
	balanceFloat := new(big.Float).SetFloat64(balance)
	multiplier := new(big.Float).SetFloat64(1e8)
	result := new(big.Float).Mul(balanceFloat, multiplier)

	resultInt, _ := result.Int64()
	return resultInt
}
