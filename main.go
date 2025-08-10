package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
	"time"
)

func main() {
	// 定义命令行参数
	var (
		configFile = flag.String("config", "config.yaml", "配置文件路径")
		checkOnly  = flag.Bool("check", false, "仅检查余额，不执行转账")
		hotWallet  = flag.String("wallet", "", "热钱包地址")
		privateKey = flag.String("key", "", "热钱包私钥（16进制格式）")
		help       = flag.Bool("help", false, "显示帮助信息")
	)
	flag.Parse()

	// 显示帮助信息
	if *help {
		showHelp()
		return
	}

	// 加载配置文件
	config, err := LoadConfig(*configFile)
	if err != nil {
		fmt.Printf("加载配置文件失败: %v\n", err)
		os.Exit(1)
	}

	// 创建批量转账实例
	batchTransfer := NewBatchTransfer(config)

	// 设置私钥
	if *privateKey != "" {
		config.BTY.HotWalletPrivateKey = *privateKey
	}

	if config.BTY.HotWalletPrivateKey == "" || config.BTY.HotWalletPrivateKey == "your_private_key_here" {
		fmt.Println("错误: 请在配置文件中设置热钱包私钥或使用 -key 参数")
		os.Exit(1)
	}

	// 设置私钥到批量转账实例
	batchTransfer.SetHotWallet("", config.BTY.HotWalletPrivateKey)

	// 根据私钥创建地址
	fmt.Println("正在根据私钥创建热钱包地址...")
	err = batchTransfer.CreateHotWalletAddress()
	if err != nil {
		fmt.Printf("创建热钱包地址失败: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("地址创建成功: %s\n", batchTransfer.hotWallet)

	// 如果命令行指定了地址，验证是否匹配
	if *hotWallet != "" && *hotWallet != batchTransfer.hotWallet {
		fmt.Printf("警告: 命令行指定的地址 %s 与私钥生成的地址 %s 不匹配\n", *hotWallet, batchTransfer.hotWallet)
		fmt.Print("是否继续使用私钥生成的地址? (y/N): ")
		var confirm string
		fmt.Scanln(&confirm)
		if strings.ToLower(confirm) != "y" && strings.ToLower(confirm) != "yes" {
			fmt.Println("已取消操作")
			return
		}
	}

	// 仅检查余额
	if *checkOnly {
		err = batchTransfer.CheckBalance()
		if err != nil {
			fmt.Printf("余额检查失败: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("余额检查完成")
		return
	}

	// 执行批量转账
	fmt.Println("=== BTY批量转账工具 ===")
	fmt.Printf("配置文件: %s\n", *configFile)
	fmt.Printf("CSV文件: %s\n", config.CSV.FilePath)
	fmt.Printf("热钱包地址: %s\n", batchTransfer.hotWallet)
	fmt.Printf("地址类型: %s\n", getAddressTypeName(config.BTY.AddressID))
	fmt.Printf("RPC地址: %s\n", config.BTY.RPCURL)
	fmt.Printf("手续费: %f BTY\n", config.BTY.Fee)
	fmt.Printf("转账间隔: %d ms\n", config.BTY.TransferInterval)
	fmt.Printf("最大并发: %d\n", config.BTY.MaxConcurrent)
	fmt.Println("========================")

	// 确认执行
	fmt.Print("\n确认执行批量转账? (y/N): ")
	var confirm string
	fmt.Scanln(&confirm)
	if strings.ToLower(confirm) != "y" && strings.ToLower(confirm) != "yes" {
		fmt.Println("已取消操作")
		return
	}

	// 执行转账
	results, err := batchTransfer.ExecuteBatchTransfer()
	if err != nil {
		fmt.Printf("批量转账失败: %v\n", err)
		os.Exit(1)
	}

	// 保存结果
	resultFile := fmt.Sprintf("transfer_results_%s.csv", time.Now().Format("20060102_150405"))
	err = batchTransfer.SaveResults(results, resultFile)
	if err != nil {
		fmt.Printf("保存结果失败: %v\n", err)
	}

	fmt.Println("\n批量转账程序执行完成!")
}

// getAddressTypeName 获取地址类型名称
func getAddressTypeName(addressID int) string {
	switch addressID {
	case 1:
		return "BTC地址(1x格式)"
	case 2:
		return "ETH地址(0x格式)"
	default:
		return "未知格式"
	}
}

// showHelp 显示帮助信息
func showHelp() {
	fmt.Println("BTY批量转账工具")
	fmt.Println("")
	fmt.Println("用法:")
	fmt.Println("  batchTransfer [选项]")
	fmt.Println("")
	fmt.Println("选项:")
	fmt.Println("  -config string")
	fmt.Println("        配置文件路径 (默认: config.yaml)")
	fmt.Println("  -check")
	fmt.Println("        仅检查余额，不执行转账")
	fmt.Println("  -wallet string")
	fmt.Println("        热钱包地址")
	fmt.Println("  -key string")
	fmt.Println("        热钱包私钥（16进制格式）")
	fmt.Println("  -help")
	fmt.Println("        显示帮助信息")
	fmt.Println("")
	fmt.Println("示例:")
	fmt.Println("  batchTransfer -config config.yaml -wallet 1HvzPof2nZLJkwUCsWgJBz2FZqJvUi8G2d -key abc123...")
	fmt.Println("  batchTransfer -check -wallet 1HvzPof2nZLJkwUCsWgJBz2FZqJvUi8G2d")
	fmt.Println("")
	fmt.Println("配置文件格式:")
	fmt.Println("  bty:")
	fmt.Println("    rpc_url: http://localhost:8801")
	fmt.Println("    hot_wallet_private_key: your_private_key_here")
	fmt.Println("    fee: 0.001")
	fmt.Println("    transfer_interval: 1000")
	fmt.Println("    max_concurrent: 5")
	fmt.Println("")
	fmt.Println("  csv:")
	fmt.Println("    file_path: transfers.csv")
	fmt.Println("    has_header: true")
	fmt.Println("")
	fmt.Println("CSV文件格式:")
	fmt.Println("  address,amount")
	fmt.Println("  1HvzPof2nZLJkwUCsWgJBz2FZqJvUi8G2d,0.1")
	fmt.Println("  1A1zP1eP5QGefi2DMPTfTL5SLmv7DivfNa,0.2")
}
