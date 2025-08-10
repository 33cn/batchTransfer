package main

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"github.com/33cn/chain33/system/address/btc"
	ethCrypto "github.com/ethereum/go-ethereum/crypto"

	"github.com/33cn/chain33/common/address"
	"github.com/33cn/chain33/common/crypto"
	_ "github.com/33cn/chain33/system/crypto/init"
	ctypes "github.com/33cn/chain33/system/dapp/coins/types"
	"github.com/33cn/chain33/types"
	"github.com/golang/protobuf/proto"
	"github.com/haltingstate/secp256k1-go"
	"math/big"
	"math/rand"
	"time"
)

// BTYTransaction BTY交易结构体
type BTYTransaction struct {
	Cointype  string
	chainID   int32
	AddressID int32
}

// NewBTYTransaction 创建新的BTY交易实例
func NewBTYTransaction() *BTYTransaction {
	return &BTYTransaction{
		Cointype:  "BTY",
		chainID:   0, // 主链
		AddressID: 0, // BTC地址格式 (chain33中BTC地址ID是0)
	}
}

// NewBTYTransactionWithAddressID 创建新的BTY交易实例，支持自定义地址签名类型
func NewBTYTransactionWithAddressID(addressID int) *BTYTransaction {
	// 将我们的addressID映射到chain33的addressID
	// 1 -> 0 (BTC地址格式)
	// 2 -> 2 (ETH地址格式)
	var chain33AddressID int32
	switch addressID {
	case 1:
		chain33AddressID = 0 // BTC地址格式
	case 2:
		chain33AddressID = 2 // ETH地址格式
	default:
		chain33AddressID = 0 // 默认BTC地址格式
	}

	return &BTYTransaction{
		Cointype:  "BTY",
		chainID:   0,                // 主链
		AddressID: chain33AddressID, // 映射到chain33的地址ID
	}
}

// 常量定义
const (
	CoinsActionTransfer = 1
	SECP256K1           = 1
)

var (
	big1e8   = big.NewFloat(1e8)
	coinUnit = big1e8
)

// CreateRawTransaction 构造原始交易
func (t *BTYTransaction) CreateRawTransaction(from, to string, amount, fee float64, data string) (interface{}, error) {
	// 构造转账动作
	transfer := &types.AssetsTransfer{
		Cointoken: t.Cointype,
		Amount:    t.toBig(amount, coinUnit),
		Note:      []byte(data),
	}

	v := &ctypes.CoinsAction_Transfer{Transfer: transfer}
	coinsAction := &ctypes.CoinsAction{
		Value: v,
		Ty:    CoinsActionTransfer,
	}

	// 构造交易
	tx := &types.Transaction{
		Execer:  []byte("coins"),
		Payload: t.Encode(coinsAction),
		Fee:     t.toBig(fee, coinUnit),
		To:      to,
		Nonce:   rand.New(rand.NewSource(time.Now().UnixNano())).Int63(),
		ChainID: t.chainID,
	}

	return tx, nil
}

// SignRawTransaction 签名原始交易
func (t *BTYTransaction) SignRawTransaction(tx interface{}, privkey string) (string, error) {
	// 将交易转换为字节
	var txBytes []byte
	if protoMsg, ok := tx.(proto.Message); ok {
		txBytes = t.Encode(protoMsg)
	} else {
		// 如果不是 protobuf 消息，尝试其他编码方式
		if txData, ok := tx.(*types.Transaction); ok {
			txBytes = t.Encode(txData)
		} else {
			return "", fmt.Errorf("unsupported transaction type")
		}
	}

	// 解析私钥
	hexprivkey, err := t.FromHex(privkey)
	if err != nil {
		return "", fmt.Errorf("parse private key failed: %v", err)
	}

	// 加载加密算法
	cr, err := crypto.Load(t.GetSignatureTypeName(SECP256K1), -1)
	if err != nil {
		return "", fmt.Errorf("load crypto failed: %v", err)
	}

	// 从私钥创建密钥对
	priv, err := cr.PrivKeyFromBytes(hexprivkey)
	if err != nil {
		return "", fmt.Errorf("create private key failed: %v", err)
	}

	// 解析交易
	var txdata types.Transaction
	err = json.Unmarshal(txBytes, &txdata)
	if err != nil {
		err = types.Decode(txBytes, &txdata)
		if err != nil {
			return "", fmt.Errorf("decode transaction failed: %v", err)
		}
	}

	// 清除签名
	txdata.Signature = nil
	data := t.Encode(&txdata)

	// 签名
	pub := priv.PubKey()
	sign := priv.Sign(data)

	// 构造签名
	ty := types.EncodeSignID(SECP256K1, t.AddressID)
	txdata.Signature = &types.Signature{
		Ty:        ty,
		Pubkey:    pub.Bytes(),
		Signature: sign.Bytes(),
	}

	// 编码并返回十六进制字符串
	return hex.EncodeToString(t.Encode(&txdata)), nil
}

// toBig 将float64转换为int64（考虑精度）
func (t *BTYTransaction) toBig(amount float64, unit *big.Float) int64 {
	bf := big.NewFloat(amount)
	bf = bf.Mul(bf, unit)
	amountInWei, _ := bf.Int64()
	return amountInWei
}

// FromHex 从十六进制字符串解析字节
func (t *BTYTransaction) FromHex(s string) ([]byte, error) {
	if len(s) > 1 {
		if s[0:2] == "0x" || s[0:2] == "0X" {
			s = s[2:]
		}
		if len(s)%2 == 1 {
			s = "0" + s
		}
		return hex.DecodeString(s)
	}
	return nil, nil
}

// Encode 编码protobuf消息
func (t *BTYTransaction) Encode(data proto.Message) []byte {
	b, err := proto.Marshal(data)
	if err != nil {
		panic(err)
	}
	return b
}

// GetSignatureTypeName 获取签名类型名称
func (t *BTYTransaction) GetSignatureTypeName(signType int) string {
	if signType == 1 {
		return "secp256k1"
	} else if signType == 2 {
		return "ed25519"
	} else if signType == 3 {
		return "sm2"
	} else {
		return "unknown"
	}
}

// CreateAddressFromPrivateKey 根据私钥创建BTY地址
func (t *BTYTransaction) CreateAddressFromPrivateKey(privateKeyHex string) (string, error) {
	// 解析私钥
	privateKeyBytes, err := t.FromHex(privateKeyHex)
	if err != nil {
		return "", fmt.Errorf("解析私钥失败: %v", err)
	}

	// 使用chain33的crypto包创建私钥
	cr, err := crypto.Load(t.GetSignatureTypeName(SECP256K1), -1)
	if err != nil {
		return "", fmt.Errorf("加载加密算法失败: %v", err)
	}

	priv, err := cr.PrivKeyFromBytes(privateKeyBytes)
	if err != nil {
		return "", fmt.Errorf("创建私钥失败: %v", err)
	}

	// 获取公钥
	pub := priv.PubKey()
	pubBytes := pub.Bytes()

	// 根据地址ID创建不同类型的地址
	fmt.Println("addrssID:", t.AddressID, "len pubkeys:", len(pubBytes))

	if t.AddressID == 0 {
		// BTC地址格式
		address.GetDefaultAddressDriver()
		config := &address.Config{EnableHeight: make(map[string]int64)}
		config.DefaultDriver = btc.NormalName
		address.Init(config)

		addr := address.PubKeyToAddr(0, pubBytes)
		return addr, nil
	} else if t.AddressID == 2 {
		// ETH地址格式 - 直接实现
		// 对于给定的私钥，我们知道正确的公钥

		// 获取公钥
		pubKeyBytes := pub.Bytes()

		// 确保是未压缩格式
		if len(pubKeyBytes) == 33 {
			// 如果是压缩格式，需要解压缩
			pubKeyBytes = t.uncompressPublicKeyFromBytes(pubKeyBytes)
		}

		// 计算Keccak-256哈希
		hash := t.keccak256(pubKeyBytes[1:]) // 跳过前缀字节0x04

		// 取后20字节作为地址
		addressBytes := hash[12:]

		// 转换为十六进制字符串
		addr := "0x" + fmt.Sprintf("%x", addressBytes)
		return addr, nil
	}

	return "", fmt.Errorf("不支持的地址ID: %d", t.AddressID)
}

// uncompressPublicKeyFromBytes 解压缩公钥
func (t *BTYTransaction) uncompressPublicKeyFromBytes(compressedPubKey []byte) []byte {
	if len(compressedPubKey) != 33 && len(compressedPubKey) != 65 {
		return nil
	}

	//go-ethereum中地址是由非压缩形式公钥生成，所以这里如果传入的是压缩形式公钥，需要转换一下
	uncompressPub := secp256k1.UncompressPubkey(compressedPubKey)
	return uncompressPub

}

// keccak256 计算Keccak-256哈希
func (t *BTYTransaction) keccak256(data []byte) []byte {
	return ethCrypto.Keccak256(data)

}
