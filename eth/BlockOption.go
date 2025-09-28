package eth

import (
	"GoEthTask1/erc20"
	"GoEthTask1/utils"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
	"golang.org/x/crypto/sha3"
	"math/big"
)

type BTransaction struct {
	FromAddress string   `json:"fromAddress"` //交易发送者
	ToAddress   string   `json:"toAddress"`   //交易接受者
	HashHex     string   `json:"hash"`        //交易hash
	Value       *big.Int `json:"value"`       //交易金额
}
type BlockSimpleInfo struct {
	ChainId       string         `json:"chainId"`       //链ID
	BlockHeader   types.Header   `json:"header"`        //区块头
	HashHex       string         `json:"hash"`          //区块HASH
	TxHashHex     string         `json:"txHash"`        //去看交易hash
	TimeStamp     uint64         `json:"timestamp"`     //区块产出时间
	BlockNumber   big.Int        `json:"blockNumber"`   //区块高度
	GasFee        uint64         `json:"gasFee"`        //gasFee
	SignerAddress string         `json:"signerAddress"` //矿工
	Transactions  []BTransaction `json:"transactions"`  //交易列表
}

/*
 * 获取区块简信息
 */
func GetBlockSimpleInfo(client *ethclient.Client, blockNumber *big.Int) (*BlockSimpleInfo, error) {
	block, err := client.BlockByNumber(context.Background(), blockNumber)
	if err != nil {
		fmt.Println("BlockByHash:", err)
		return nil, err
	}
	chainId, err := client.ChainID(context.Background())
	simpleInfo := new(BlockSimpleInfo)
	simpleInfo.ChainId = chainId.String()
	simpleInfo.BlockHeader = *block.Header()
	simpleInfo.HashHex = block.Hash().Hex()
	simpleInfo.TxHashHex = block.TxHash().Hex()
	simpleInfo.TimeStamp = block.Time()
	simpleInfo.BlockNumber = *block.Number()
	simpleInfo.GasFee = block.GasUsed()
	simpleInfo.SignerAddress = block.Coinbase().Hex()

	txSginer := types.NewLondonSigner(chainId)
	transcations := make([]BTransaction, 0)
	for _, tx := range block.Transactions() {
		transaction := new(BTransaction)
		transaction.ToAddress = tx.To().Hex()
		transaction.HashHex = tx.Hash().Hex()
		//还原发送者
		from, _ := types.Sender(txSginer, tx)
		transaction.FromAddress = from.Hex()
		transaction.Value = tx.Value()
		transcations = append(transcations, *transaction)
	}
	simpleInfo.Transactions = transcations

	bts, _ := json.MarshalIndent(simpleInfo, "", " ")
	fmt.Println("区块简要信息：", string(bts))
	return simpleInfo, nil
}

/*
 * 发起转账交易
 */
func SendTransfer(client *ethclient.Client,
	tokenAddressHex string, //合约地址 不填就是eth
	privateKeyHex string, //私钥
	toAddressHex string, //转给谁
	amount string, //铭文金额
	monitor *TransactionMonitor) (string, error) {
	amountWei, err := utils.UnitToWei(amount)
	if amountWei.Cmp(big.NewInt(0)) <= 0 || err != nil {
		return "", errors.New("amount must big than zero")
	}
	chainId, err := client.ChainID(context.Background())
	if err != nil {
		fmt.Println("ChainId:", err)
		return "", err
	}
	privateKey, err := crypto.HexToECDSA(privateKeyHex)
	if err != nil {
		fmt.Println("私钥解析失败:", err)
		return "", err
	}
	fromAddress := crypto.PubkeyToAddress(privateKey.PublicKey)
	fmt.Println("fromAddress:", fromAddress)
	toAddress := common.HexToAddress(toAddressHex)
	feeHistory, err := client.FeeHistory(context.Background(), 20, nil, []float64{0.5})
	if err != nil {
		fmt.Println("获取历史交易小费失败", err)
		return "", err
	}
	var gasPrice *big.Int
	if len(feeHistory.Reward) > 0 {
		gasPrice = feeHistory.Reward[0][0]
	} else {
		gasPrice = big.NewInt(2000000000)
	}
	fmt.Println("gasPrice:", gasPrice)
	var maxGasPrice *big.Int
	if len(feeHistory.BaseFee) > 0 {
		maxGasPrice = new(big.Int).Mul(big.NewInt(2), feeHistory.BaseFee[len(feeHistory.BaseFee)-1])
		maxGasPrice = maxGasPrice.Add(maxGasPrice, gasPrice)
	} else {
		maxGasPrice = gasPrice
	}
	fmt.Println("maxGasPrice:", maxGasPrice)
	noce, err := client.PendingNonceAt(context.Background(), fromAddress)
	fmt.Println("noce:", noce)
	var txHash common.Hash
	if len(tokenAddressHex) < 10 {
		//eth token transfer
		gasLimit, err := client.EstimateGas(context.Background(), ethereum.CallMsg{
			From:  fromAddress,
			To:    &toAddress,
			Value: amountWei,
		})
		if err != nil {
			return "", err
		}
		txData := types.DynamicFeeTx{
			ChainID:   chainId,
			Nonce:     noce,
			GasTipCap: gasPrice,
			GasFeeCap: maxGasPrice,
			Gas:       gasLimit,
			To:        &toAddress,
			Value:     amountWei,
		}
		//使用london签名器
		signer := types.NewLondonSigner(chainId)
		unsignedTx := types.NewTx(&txData)
		signedTx, err := types.SignTx(unsignedTx, signer, privateKey)
		if err != nil {
			fmt.Println("交易数据签名失败", err)
			return "", err
		}
		err = client.SendTransaction(context.Background(), signedTx)
		if err != nil {
			fmt.Println("转账失败 ", err)
			return "", err
		}
		txHash = signedTx.Hash()
		fmt.Println("转账发起成功, 交易hash:", signedTx.Hash().Hex())
	} else {
		tokenAddress := common.HexToAddress(tokenAddressHex)
		Erc20Instance, err := erc20.NewErc20(tokenAddress, client)
		if err != nil {
			fmt.Println(err)
			return "", err
		}
		method := []byte("transfer(address,uint256)")
		keccak256 := sha3.NewLegacyKeccak256()
		keccak256.Write(method)
		methodId := keccak256.Sum(nil)[:4]
		packageData := make([]byte, 0)
		packageData = append(packageData, methodId...)
		packageData = append(packageData, common.LeftPadBytes(toAddress.Bytes(), 32)...)
		packageData = append(packageData, common.LeftPadBytes(amountWei.Bytes(), 32)...)
		gasLimit, err := client.EstimateGas(context.Background(), ethereum.CallMsg{
			From: fromAddress,
			To:   &tokenAddress,
			Data: packageData,
		})
		if err != nil {
			fmt.Println("gasLimit error:", err)
			return "", err
		}

		//交易授权
		auth, err := bind.NewKeyedTransactorWithChainID(privateKey, chainId)
		auth.GasLimit = gasLimit
		auth.GasTipCap = gasPrice
		auth.GasFeeCap = maxGasPrice
		auth.Value = big.NewInt(0)
		auth.Nonce = big.NewInt(int64(noce))
		if err != nil {
			fmt.Println("创建交易授权失败：", err)
			return "", err
		}
		tx, err := Erc20Instance.Transfer(auth, toAddress, amountWei)
		if err != nil {
			fmt.Println("发起转账交易失败", err)
			return "", err
		}
		txHash = tx.Hash()
		fmt.Println("交易Hash:", tx.Hash().Hex())
	}
	monitor.monitorTransaction(txHash)
	for {
		txResult := <-monitor.ResultHash()
		switch txResult.Status {
		case "pending":
			fmt.Println("交易查询中...", txResult.TxHash)
		case "success":
			fmt.Println("交易成功...", txResult.TxHash)
		case "failed":
			fmt.Println("交易失败...", txResult.TxHash)
		}
	}
	return "", nil
}
