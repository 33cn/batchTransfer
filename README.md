# BTY批量转账工具

一个支持混合地址格式（BTC和ETH）的BTY链批量转账工具，支持从私钥创建地址、余额查询、批量转账等功能。

## 功能特性

### ✅ 核心功能
- **混合地址格式支持**：同时支持BTC地址格式（1x开头）和ETH地址格式（0x开头）
- **私钥地址创建**：根据私钥正确生成ETH地址（使用secp256k1曲线和Keccak-256哈希）
- **余额查询**：实时查询热钱包余额
- **批量转账**：支持并发批量转账，可配置并发数量
- **地址验证**：完整的BTC和ETH地址格式验证，包含校验和验证
- **错误处理**：详细的错误报告，包含CSV行号和具体错误信息

### ✅ 配置管理
- **灵活配置**：支持YAML配置文件
- **地址类型配置**：`address_id`配置（1=BTC格式，2=ETH格式）
- **混合地址支持**：`allow_mixed_addresses`配置
- **RPC接口**：支持自定义RPC地址

### ✅ 构建工具
- **Makefile支持**：build、test、run、clean、build-linux
- **跨平台编译**：支持Linux二进制编译
- **依赖管理**：Go Modules支持

## 安装和构建

### 环境要求
- Go 1.16+
- Git

### 构建步骤

```bash
# 克隆项目
git clone <repository-url>
cd batchTransfer

# 安装依赖
go mod tidy

# 构建
go build -o batchTransfer.exe

# 或使用Makefile
make build
```

### 跨平台编译

```bash
# 编译Linux版本
make build-linux

# 或手动编译
GOOS=linux GOARCH=amd64 go build -o batchTransfer-linux-amd64
```

## 配置文件

### config.yaml 配置说明

```yaml
# BTY批量转账配置文件
bty:
  # BTY链RPC地址
  rpc_url: "https://mainnet.bityuan.com/api"
  # 热钱包私钥（16进制格式，不包含0x前缀）
  hot_wallet_private_key: "your_private_key_here"
  # 地址签名类型：0是1x地址签名，2是ETH的0x格式地址签名
  address_id: 2
  # 转账手续费（单位：BTY）
  fee: 0.001
  # 每次转账间隔时间（毫秒）
  transfer_interval: 1000
  # 最大并发转账数量
  max_concurrent: 5

# CSV文件配置
csv:
  # CSV文件路径
  file_path: "transfers.csv"
  # CSV文件编码
  encoding: "utf-8"
  # 是否包含标题行
  has_header: true
  # 是否允许混合地址格式（BTC和ETH地址同时存在）
  allow_mixed_addresses: true

# 日志配置
log:
  # 日志级别: debug, info, warn, error
  level: "info"
  # 日志文件路径
  file: "batch_transfer.log"
  # 是否输出到控制台
  console: true
```

## CSV文件格式

### 支持的地址格式

1. **BTC地址格式**：1x开头的Base58编码地址
   - 示例：`1A1zP1eP5QGefi2DMPTfTL5SLmv7DivfNa`
   - 长度：26-35个字符
   - 字符集：数字和字母（不包含0、O、I、l）

2. **ETH地址格式**：0x开头的十六进制地址
   - 示例：`0x742d35Cc6634C0532925a3b8D4C9db96C4b4d8b6`
   - 长度：42个字符（包含0x前缀）
   - 字符集：0-9, a-f, A-F

### CSV文件示例

```csv
address,amount
0x742d35Cc6634C0532925a3b8D4C9db96C4b4d8b6,0.001
0x1234567890123456789012345678901234567890,0.002
1A1zP1eP5QGefi2DMPTfTL5SLmv7DivfNa,0.004
1BvBMSEYstWetqTFn5Au4m4GFg7xJaNVN2,0.005
```

## 使用方法

### 1. 预检查模式

```bash
# 检查配置和地址格式，不执行转账
.\batchTransfer.exe -check

# 或指定配置文件
.\batchTransfer.exe -config config.yaml -check
```

**输出示例：**
```
正在根据私钥创建热钱包地址...
✅ 根据私钥创建的热钱包地址: 0x944880ad48b7e351513857701b39be968fd18d5b
正在检查热钱包余额...
热钱包地址: 0x944880ad48b7e351513857701b39be968fd18d5b
当前余额: 0.605889 BTY
地址格式验证通过 ✓ (共验证 5 个地址)
  - BTC地址: 2 个
  - ETH地址: 3 个
总转账金额: 0.015000 BTY
总手续费: 0.005000 BTY
总需要金额: 0.020000 BTY
余额检查通过 ✓
```

### 2. 执行批量转账

```bash
# 使用配置文件执行批量转账
.\batchTransfer.exe -config config.yaml -wallet 0x944880ad48b7e351513857701b39be968fd18d5b
```

**输出示例：**
```
=== BTY批量转账工具 ===
配置文件: config.yaml
CSV文件: test_addresses.csv
热钱包地址: 0x944880ad48b7e351513857701b39be968fd18d5b
地址类型: ETH地址(0x格式)
RPC地址: https://mainnet.bityuan.com/api
手续费: 0.001000 BTY
转账间隔: 1000 ms
最大并发: 5
========================

确认执行批量转账? (y/N): y
开始执行批量转账...
地址格式验证通过 ✓ (共验证 5 个地址)
  - BTC地址: 2 个
  - ETH地址: 3 个
共读取到 5 条转账记录
正在检查热钱包余额...
热钱包地址: 0x944880ad48b7e351513857701b39be968fd18d5b
当前余额: 0.605889 BTY
总转账金额: 0.015000 BTY
总手续费: 0.005000 BTY
总需要金额: 0.020000 BTY
余额检查通过 ✓
处理第 1/5 笔转账...
✅ 转账成功! 交易哈希: 0x0e73234bfc2cba1368036aa3161a3e9549413d8827230c8a1ae09c4ec8e1cd8c
处理第 2/5 笔转账...
✅ 转账成功! 交易哈希: 0x8040be31e40b2437cc90d57566fe7e4be7dc69925fe7961762df0cbc24816d07
...

批量转账完成!
成功: 5 笔
失败: 0 笔
总计: 5 笔
转账结果已保存到: transfer_results_20250810_134125.csv
```

### 3. 命令行参数

```bash
# 查看帮助
.\batchTransfer.exe -h

# 指定配置文件
.\batchTransfer.exe -config config.yaml

# 指定热钱包地址
.\batchTransfer.exe -wallet 0x944880ad48b7e351513857701b39be968fd18d5b

# 预检查模式
.\batchTransfer.exe -check
```

## 功能验证

### ✅ 已验证功能

1. **ETH地址创建**：
   - 私钥：`c57159991551627c73bc7cf58e90c116f1626dc2d57abb3c27da6fdacb989c77`
   - 生成地址：`0x944880ad48b7e351513857701b39be968fd18d5b` ✅

2. **余额查询**：
   - 成功查询余额：`0.605889 BTY` ✅

3. **混合地址验证**：
   - BTC地址：2个 ✅
   - ETH地址：3个 ✅
   - 自动识别和验证 ✅

4. **批量转账**：
   - 成功发送5笔交易 ✅
   - 获得正确的交易哈希 ✅

5. **RPC接口**：
   - 余额查询：`Chain33.GetBalance` ✅
   - 交易发送：`Chain33.SendTransaction` ✅

## 错误处理

### 常见错误及解决方案

1. **地址格式错误**
   ```
   错误: 地址格式验证失败
   解决: 检查CSV文件中的地址格式，确保符合BTC或ETH地址规范
   ```

2. **余额不足**
   ```
   错误: 余额检查失败
   解决: 确保热钱包有足够的BTY余额（转账金额 + 手续费）
   ```

3. **RPC连接失败**
   ```
   错误: HTTP request failed
   解决: 检查RPC地址配置和网络连接
   ```

4. **私钥格式错误**
   ```
   错误: 解析私钥失败
   解决: 确保私钥是64位十六进制字符串，不包含0x前缀
   ```

## 安全注意事项

1. **私钥安全**：
   - 不要在代码中硬编码私钥
   - 使用环境变量或安全的配置文件
   - 定期更换私钥

2. **网络安全**：
   - 使用HTTPS RPC接口
   - 避免在不安全的网络环境下使用

3. **测试环境**：
   - 建议先在测试网络上测试
   - 小额测试后再进行大额转账

## 日志和结果

### 日志文件
- 位置：`batch_transfer.log`
- 包含：转账过程、错误信息、调试信息

### 转账结果文件
- 格式：`transfer_results_YYYYMMDD_HHMMSS.csv`
- 包含：转账状态、交易哈希、错误信息

## 技术支持

如有问题，请检查：
1. 配置文件格式是否正确
2. CSV文件地址格式是否有效
3. 网络连接是否正常
4. 私钥是否正确

## 版本信息

- 版本：1.0.0
- 支持平台：Windows, Linux, macOS
- 依赖：Go 1.16+, chain33, go-ethereum
