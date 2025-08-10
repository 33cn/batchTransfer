package main

import (
	"crypto/sha256"
	"fmt"
	"math/big"
	"regexp"
	"strings"
)

// AddressType 地址类型
type AddressType int

const (
	AddressTypeBTC AddressType = iota + 1 // 1x BTC地址格式
	AddressTypeETH                        // 0x ETH地址格式
)

// AddressValidator 地址验证器
type AddressValidator struct {
	addressID int  // 1是1x地址签名，2是ETH的0x格式地址签名
	hasHeader bool // 是否有标题行
}

// NewAddressValidator 创建新的地址验证器
func NewAddressValidator(addressID int, hasHeader bool) *AddressValidator {
	return &AddressValidator{
		addressID: addressID,
		hasHeader: hasHeader,
	}
}

// ValidateAddress 验证地址格式
func (av *AddressValidator) ValidateAddress(address string) (AddressType, error) {
	// 去除空格
	address = strings.TrimSpace(address)

	if len(address) == 0 {
		return 0, fmt.Errorf("地址不能为空")
	}

	// 检查BTC地址格式 (1x开头)
	if strings.HasPrefix(address, "1") {
		return av.validateBTCAddress(address)
	}

	// 检查ETH地址格式 (0x开头)
	if strings.HasPrefix(address, "0x") {
		return av.validateETHAddress(address)
	}

	return 0, fmt.Errorf("不支持的地址格式，必须是1x开头的BTC地址或0x开头的ETH地址")
}

// validateBTCAddress 验证BTC地址格式
func (av *AddressValidator) validateBTCAddress(address string) (AddressType, error) {
	// BTC地址长度检查 (26-35个字符)
	if len(address) < 26 || len(address) > 35 {
		return 0, fmt.Errorf("BTC地址长度不正确，应为26-35个字符，当前长度: %d", len(address))
	}

	// BTC地址字符检查 (只允许数字和字母，不包含0、O、I、l)
	btcRegex := regexp.MustCompile(`^[13][a-km-zA-HJ-NP-Z1-9]{25,34}$`)
	if !btcRegex.MatchString(address) {
		return 0, fmt.Errorf("BTC地址格式不正确，包含无效字符")
	}

	// 简单的校验和验证
	if !av.validateBTCChecksum(address) {
		return 0, fmt.Errorf("BTC地址校验和验证失败")
	}

	return AddressTypeBTC, nil
}

// validateETHAddress 验证ETH地址格式
func (av *AddressValidator) validateETHAddress(address string) (AddressType, error) {
	// ETH地址长度检查 (42个字符，包含0x前缀)
	if len(address) != 42 {
		return 0, fmt.Errorf("ETH地址长度不正确，应为42个字符(包含0x前缀)，当前长度: %d", len(address))
	}

	// ETH地址字符检查 (0x + 40个十六进制字符)
	ethRegex := regexp.MustCompile(`^0x[a-fA-F0-9]{40}$`)
	if !ethRegex.MatchString(address) {
		return 0, fmt.Errorf("ETH地址格式不正确，必须是0x开头的40位十六进制字符")
	}

	// 检查是否为全零地址
	if address == "0x0000000000000000000000000000000000000000" {
		return 0, fmt.Errorf("ETH地址不能为零地址")
	}

	return AddressTypeETH, nil
}

// validateBTCChecksum 验证BTC地址校验和
func (av *AddressValidator) validateBTCChecksum(address string) bool {
	// 这里实现一个简单的BTC地址校验和验证
	// 实际项目中可能需要更复杂的验证逻辑

	// 解码Base58
	decoded, err := av.base58Decode(address)
	if err != nil {
		return false
	}

	// 检查长度
	if len(decoded) < 4 {
		return false
	}

	// 提取校验和
	payload := decoded[:len(decoded)-4]
	checksum := decoded[len(decoded)-4:]

	// 计算校验和
	hash1 := sha256.Sum256(payload)
	hash2 := sha256.Sum256(hash1[:])
	calculatedChecksum := hash2[:4]

	// 比较校验和
	for i := 0; i < 4; i++ {
		if checksum[i] != calculatedChecksum[i] {
			return false
		}
	}

	return true
}

// base58Decode Base58解码
func (av *AddressValidator) base58Decode(input string) ([]byte, error) {
	// Base58字符集
	alphabet := "123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz"

	// 创建字符到索引的映射
	charMap := make(map[byte]int)
	for i, char := range alphabet {
		charMap[byte(char)] = i
	}

	// 解码
	var result big.Int
	base := big.NewInt(58)

	for _, char := range input {
		if index, exists := charMap[byte(char)]; exists {
			result.Mul(&result, base)
			result.Add(&result, big.NewInt(int64(index)))
		} else {
			return nil, fmt.Errorf("无效的Base58字符: %c", char)
		}
	}

	// 转换为字节数组
	bytes := result.Bytes()

	// 处理前导零
	leadingZeros := 0
	for _, char := range input {
		if char == '1' {
			leadingZeros++
		} else {
			break
		}
	}

	resultBytes := make([]byte, leadingZeros+len(bytes))
	copy(resultBytes[leadingZeros:], bytes)

	return resultBytes, nil
}

// ValidateAddresses 批量验证地址
func (av *AddressValidator) ValidateAddresses(addresses []string) ([]AddressValidationResult, error) {
	var results []AddressValidationResult
	var errors []string

	for i, address := range addresses {
		lineNum := i + 1
		if av.hasHeader {
			lineNum++ // 如果有标题行，行号加1
		}

		addressType, err := av.ValidateAddress(address)
		result := AddressValidationResult{
			LineNumber:  lineNum,
			Address:     address,
			AddressType: addressType,
			IsValid:     err == nil,
			Error:       err,
		}

		results = append(results, result)

		if err != nil {
			errors = append(errors, fmt.Sprintf("第%d行: %s - %v", lineNum, address, err))
		}
	}

	// 如果有错误，返回详细的错误信息
	if len(errors) > 0 {
		return results, fmt.Errorf("地址验证失败:\n%s", strings.Join(errors, "\n"))
	}

	return results, nil
}

// ValidateAddressesMixed 批量验证混合地址格式（允许BTC和ETH格式同时存在）
func (av *AddressValidator) ValidateAddressesMixed(addresses []string) ([]AddressValidationResult, error) {
	var results []AddressValidationResult
	var errors []string

	for i, address := range addresses {
		lineNum := i + 1
		if av.hasHeader {
			lineNum++ // 如果有标题行，行号加1
		}

		addressType, err := av.ValidateAddress(address)
		result := AddressValidationResult{
			LineNumber:  lineNum,
			Address:     address,
			AddressType: addressType,
			IsValid:     err == nil,
			Error:       err,
		}

		results = append(results, result)

		if err != nil {
			errors = append(errors, fmt.Sprintf("第%d行: %s - %v", lineNum, address, err))
		}
	}

	// 如果有错误，返回详细的错误信息
	if len(errors) > 0 {
		return results, fmt.Errorf("地址验证失败:\n%s", strings.Join(errors, "\n"))
	}

	return results, nil
}

// AddressValidationResult 地址验证结果
type AddressValidationResult struct {
	LineNumber  int
	Address     string
	AddressType AddressType
	IsValid     bool
	Error       error
}

// GetAddressTypeString 获取地址类型字符串
func (at AddressType) String() string {
	switch at {
	case AddressTypeBTC:
		return "BTC地址(1x格式)"
	case AddressTypeETH:
		return "ETH地址(0x格式)"
	default:
		return "未知地址类型"
	}
}

// IsValidAddressFormat 检查地址格式是否与配置的addressID匹配
func (av *AddressValidator) IsValidAddressFormat(address string) error {
	addressType, err := av.ValidateAddress(address)
	if err != nil {
		return err
	}

	// 检查地址类型是否与配置匹配
	if av.addressID == 1 && addressType != AddressTypeBTC {
		return fmt.Errorf("配置为BTC地址格式(address_id=1)，但提供了ETH地址格式")
	}
	if av.addressID == 2 && addressType != AddressTypeETH {
		return fmt.Errorf("配置为ETH地址格式(address_id=2)，但提供了BTC地址格式")
	}

	return nil
}
