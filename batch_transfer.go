package main

import (
	"encoding/csv"
	"fmt"
	"os"
	"sync"
	"time"
)

// BatchTransfer 批量转账结构体
type BatchTransfer struct {
	config     *Config
	btyClient  *BTYClient
	btyTx      *BTYTransaction
	csvProc    *CSVProcessor
	hotWallet  string
	privateKey string
}

// TransferResult 转账结果结构体
type TransferResult struct {
	Index     int
	Address   string
	Amount    float64
	TxHash    string
	Success   bool
	Error     error
	Timestamp time.Time
}

// NewBatchTransfer 创建新的批量转账实例
func NewBatchTransfer(config *Config) *BatchTransfer {
	return &BatchTransfer{
		config:    config,
		btyClient: NewBTYClient(config.BTY.RPCURL),
		btyTx:     NewBTYTransactionWithAddressID(config.BTY.AddressID),
		csvProc:   NewCSVProcessor(config.CSV.FilePath, config.CSV.HasHeader, config.BTY.AddressID),
	}
}

// SetHotWallet 设置热钱包信息
func (bt *BatchTransfer) SetHotWallet(address, privateKey string) {
	bt.hotWallet = address
	bt.privateKey = privateKey
	if address != "" {
		fmt.Println("HotWallet Address:", bt.hotWallet)
	}
}

// CreateHotWalletAddress 根据私钥创建热钱包地址
func (bt *BatchTransfer) CreateHotWalletAddress() error {
	if bt.privateKey == "" {
		return fmt.Errorf("私钥不能为空")
	}

	fmt.Printf("正在使用私钥创建地址...\n")
	fmt.Printf("私钥: %s\n", bt.privateKey)
	fmt.Printf("配置的地址类型: %s\n", getAddressTypeName(int(bt.btyTx.AddressID)))

	// 根据私钥创建地址
	address, err := bt.btyTx.CreateAddressFromPrivateKey(bt.privateKey)
	if err != nil {
		return fmt.Errorf("创建地址失败: %v", err)
	}

	bt.hotWallet = address
	fmt.Printf("✅ 根据私钥创建的热钱包地址: %s\n", address)
	return nil
}

// CheckBalance 检查热钱包余额是否充足
func (bt *BatchTransfer) CheckBalance() error {
	fmt.Println("正在检查热钱包余额...")

	balance, err := bt.btyClient.GetBalance(bt.hotWallet)
	if err != nil {
		return fmt.Errorf("查询热钱包余额失败: %v", err)
	}

	balanceFloat := FormatBalance(balance)
	fmt.Printf("热钱包地址: %s\n", bt.hotWallet)
	fmt.Printf("当前余额: %f BTY\n", balanceFloat)

	// 读取转账记录
	records, err := bt.csvProc.ReadTransferRecords()
	if err != nil {
		return fmt.Errorf("读取转账记录失败: %v", err)
	}

	// 计算总转账金额
	totalAmount := bt.csvProc.CalculateTotalAmount(records)
	totalFees := float64(len(records)) * bt.config.BTY.Fee
	totalNeeded := totalAmount + totalFees

	fmt.Printf("总转账金额: %f BTY\n", totalAmount)
	fmt.Printf("总手续费: %f BTY\n", totalFees)
	fmt.Printf("总需要金额: %f BTY\n", totalNeeded)

	if balanceFloat < totalNeeded {
		return fmt.Errorf("余额不足: 当前余额 %f BTY, 需要 %f BTY", balanceFloat, totalNeeded)
	}

	fmt.Println("余额检查通过 ✓")
	return nil
}

// ExecuteBatchTransfer 执行批量转账
func (bt *BatchTransfer) ExecuteBatchTransfer() ([]TransferResult, error) {
	fmt.Println("开始执行批量转账...")

	// 读取转账记录
	records, err := bt.csvProc.ReadTransferRecords()
	if err != nil {
		return nil, fmt.Errorf("读取转账记录失败: %v", err)
	}

	// 验证记录
	err = bt.csvProc.ValidateRecords(records)
	if err != nil {
		return nil, fmt.Errorf("验证转账记录失败: %v", err)
	}

	fmt.Printf("共读取到 %d 条转账记录\n", len(records))

	// 检查余额
	err = bt.CheckBalance()
	if err != nil {
		return nil, err
	}

	// 执行转账
	results := make([]TransferResult, 0, len(records))

	if bt.config.BTY.MaxConcurrent > 1 {
		results = bt.executeConcurrentTransfer(records)
	} else {
		results = bt.executeSequentialTransfer(records)
	}

	// 统计结果
	successCount := 0
	failedCount := 0
	for _, result := range results {
		if result.Success {
			successCount++
		} else {
			failedCount++
		}
	}

	fmt.Printf("\n批量转账完成!\n")
	fmt.Printf("成功: %d 笔\n", successCount)
	fmt.Printf("失败: %d 笔\n", failedCount)
	fmt.Printf("总计: %d 笔\n", len(results))

	return results, nil
}

// executeSequentialTransfer 顺序执行转账
func (bt *BatchTransfer) executeSequentialTransfer(records []TransferRecord) []TransferResult {
	results := make([]TransferResult, 0, len(records))

	for i, record := range records {
		fmt.Printf("\n处理第 %d/%d 笔转账...\n", i+1, len(records))
		fmt.Printf("地址: %s\n", record.Address)
		fmt.Printf("金额: %f BTY\n", record.Amount)

		result := bt.executeSingleTransfer(i, record)
		results = append(results, result)

		// 添加延迟
		if i < len(records)-1 && bt.config.BTY.TransferInterval > 0 {
			time.Sleep(time.Duration(bt.config.BTY.TransferInterval) * time.Millisecond)
		}
	}

	return results
}

// executeConcurrentTransfer 并发执行转账
func (bt *BatchTransfer) executeConcurrentTransfer(records []TransferRecord) []TransferResult {
	results := make([]TransferResult, len(records))
	var wg sync.WaitGroup
	semaphore := make(chan struct{}, bt.config.BTY.MaxConcurrent)

	for i, record := range records {
		wg.Add(1)
		go func(index int, record TransferRecord) {
			defer wg.Done()
			semaphore <- struct{}{}        // 获取信号量
			defer func() { <-semaphore }() // 释放信号量

			fmt.Printf("处理第 %d/%d 笔转账...\n", index+1, len(records))
			result := bt.executeSingleTransfer(index, record)
			results[index] = result
		}(i, record)
	}

	wg.Wait()
	return results
}

// executeSingleTransfer 执行单笔转账
func (bt *BatchTransfer) executeSingleTransfer(index int, record TransferRecord) TransferResult {
	result := TransferResult{
		Index:     index,
		Address:   record.Address,
		Amount:    record.Amount,
		Timestamp: time.Now(),
	}

	// 构造交易
	tx, err := bt.btyTx.CreateRawTransaction(bt.hotWallet, record.Address, record.Amount, bt.config.BTY.Fee, "")
	if err != nil {
		result.Error = fmt.Errorf("构造交易失败: %v", err)
		result.Success = false
		fmt.Printf("❌ 构造交易失败: %v\n", err)
		return result
	}

	// 签名交易
	signedTx, err := bt.btyTx.SignRawTransaction(tx, bt.privateKey)
	if err != nil {
		result.Error = fmt.Errorf("签名交易失败: %v", err)
		result.Success = false
		fmt.Printf("❌ 签名交易失败: %v\n", err)
		return result
	}

	// 发送交易
	txHash, err := bt.btyClient.SendTransaction(signedTx)
	if err != nil {
		result.Error = fmt.Errorf("发送交易失败: %v", err)
		result.Success = false
		fmt.Printf("❌ 发送交易失败: %v\n", err)
		return result
	}

	result.TxHash = txHash
	result.Success = true
	fmt.Printf("✅ 转账成功! 交易哈希: %s\n", txHash)

	return result
}

// SaveResults 保存转账结果
func (bt *BatchTransfer) SaveResults(results []TransferResult, filename string) error {
	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("创建结果文件失败: %v", err)
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// 写入标题行
	headers := []string{"序号", "地址", "金额", "交易哈希", "状态", "错误信息", "时间戳"}
	err = writer.Write(headers)
	if err != nil {
		return fmt.Errorf("写入标题行失败: %v", err)
	}

	// 写入数据行
	for _, result := range results {
		status := "成功"
		if !result.Success {
			status = "失败"
		}

		errorMsg := ""
		if result.Error != nil {
			errorMsg = result.Error.Error()
		}

		row := []string{
			fmt.Sprintf("%d", result.Index+1),
			result.Address,
			fmt.Sprintf("%.8f", result.Amount),
			result.TxHash,
			status,
			errorMsg,
			result.Timestamp.Format("2006-01-02 15:04:05"),
		}

		err = writer.Write(row)
		if err != nil {
			return fmt.Errorf("写入数据行失败: %v", err)
		}
	}

	fmt.Printf("转账结果已保存到: %s\n", filename)
	return nil
}
