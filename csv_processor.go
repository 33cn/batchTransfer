package main

import (
	"encoding/csv"
	"fmt"
	"math/big"
	"os"
	"strconv"
	"strings"
)

// TransferRecord 转账记录结构体
type TransferRecord struct {
	Address string
	Amount  float64
}

// CSVProcessor CSV处理器
type CSVProcessor struct {
	FilePath         string
	HasHeader        bool
	AddressValidator *AddressValidator
}

// NewCSVProcessor 创建新的CSV处理器
func NewCSVProcessor(filePath string, hasHeader bool, addressID int) *CSVProcessor {
	return &CSVProcessor{
		FilePath:         filePath,
		HasHeader:        hasHeader,
		AddressValidator: NewAddressValidator(addressID, hasHeader),
	}
}

// ReadTransferRecords 读取转账记录
func (p *CSVProcessor) ReadTransferRecords() ([]TransferRecord, error) {
	file, err := os.Open(p.FilePath)
	if err != nil {
		return nil, fmt.Errorf("open CSV file failed: %v", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("read CSV file failed: %v", err)
	}

	var transferRecords []TransferRecord
	var addresses []string
	startIndex := 0

	// 如果有标题行，跳过第一行
	if p.HasHeader && len(records) > 0 {
		startIndex = 1
	}

	// 解析每一行
	for i := startIndex; i < len(records); i++ {
		record := records[i]
		if len(record) < 2 {
			continue // 跳过格式不正确的行
		}

		address := strings.TrimSpace(record[0])
		amountStr := record[1]

		// 跳过空地址
		if len(address) == 0 {
			continue
		}

		// 收集地址用于验证
		addresses = append(addresses, address)

		// 解析金额
		amount, err := strconv.ParseFloat(amountStr, 64)
		if err != nil {
			fmt.Printf("警告: 第%d行金额解析失败: %s, 跳过此行\n", i+1, amountStr)
			continue
		}

		// 验证金额
		if amount <= 0 {
			fmt.Printf("警告: 第%d行金额必须大于0: %f, 跳过此行\n", i+1, amount)
			continue
		}

		transferRecords = append(transferRecords, TransferRecord{
			Address: address,
			Amount:  amount,
		})
	}

	// 验证所有地址格式（支持混合格式）
	if len(addresses) > 0 {
		validationResults, err := p.AddressValidator.ValidateAddressesMixed(addresses)
		if err != nil {
			return nil, fmt.Errorf("地址格式验证失败: %v", err)
		}

		// 检查是否有无效地址
		var invalidAddresses []string
		var btcCount, ethCount int
		for _, result := range validationResults {
			if !result.IsValid {
				invalidAddresses = append(invalidAddresses,
					fmt.Sprintf("第%d行: %s - %v", result.LineNumber, result.Address, result.Error))
			} else {
				// 统计地址类型
				switch result.AddressType {
				case AddressTypeBTC:
					btcCount++
				case AddressTypeETH:
					ethCount++
				}
			}
		}

		if len(invalidAddresses) > 0 {
			return nil, fmt.Errorf("发现无效地址格式:\n%s", strings.Join(invalidAddresses, "\n"))
		}

		fmt.Printf("地址格式验证通过 ✓ (共验证 %d 个地址)\n", len(addresses))
		if btcCount > 0 {
			fmt.Printf("  - BTC地址: %d 个\n", btcCount)
		}
		if ethCount > 0 {
			fmt.Printf("  - ETH地址: %d 个\n", ethCount)
		}
	}

	return transferRecords, nil
}

// CalculateTotalAmount 计算总转账金额
func (p *CSVProcessor) CalculateTotalAmount(records []TransferRecord) float64 {
	total := 0.0
	for _, record := range records {
		total += record.Amount
	}
	return total
}

// ValidateRecords 验证转账记录
func (p *CSVProcessor) ValidateRecords(records []TransferRecord) error {
	if len(records) == 0 {
		return fmt.Errorf("没有有效的转账记录")
	}

	for i, record := range records {
		// 验证地址格式（简单验证）
		if len(record.Address) == 0 {
			return fmt.Errorf("第%d行地址为空", i+1)
		}

		// 验证金额
		if record.Amount <= 0 {
			return fmt.Errorf("第%d行金额必须大于0: %f", i+1, record.Amount)
		}
	}

	return nil
}

// FormatAmount 格式化金额显示
func FormatAmount(amount float64) string {
	return fmt.Sprintf("%.8f", amount)
}

// ParseAmount 解析金额字符串
func ParseAmount(amountStr string) (float64, error) {
	return strconv.ParseFloat(amountStr, 64)
}

// ConvertToSatoshi 将BTY转换为聪（最小单位）
func ConvertToSatoshi(amount float64) int64 {
	amountFloat := new(big.Float).SetFloat64(amount)
	multiplier := new(big.Float).SetFloat64(1e8)
	result := new(big.Float).Mul(amountFloat, multiplier)

	resultInt, _ := result.Int64()
	return resultInt
}

// ConvertFromSatoshi 将聪转换为BTY
func ConvertFromSatoshi(satoshi int64) float64 {
	satoshiFloat := new(big.Float).SetInt64(satoshi)
	divisor := new(big.Float).SetFloat64(1e8)
	result := new(big.Float).Quo(satoshiFloat, divisor)

	resultFloat, _ := result.Float64()
	return resultFloat
}
