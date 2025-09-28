package eth

import (
	"GoEthTask1/contracts"
	"context"
	"fmt"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
	"math/big"
)

/*
 * 调用合约方法
 */
func IncrNumber(client *ethclient.Client, privateKeyHex string, contractAddressHex string, monitor *TransactionMonitor) error {
	contractAddress := common.HexToAddress(contractAddressHex)
	Contract, err := contracts.NewContract(contractAddress, client)
	if err != nil {
		fmt.Println(err)
		return err
	}
	chainId, err := client.ChainID(context.Background())
	privateKey, err := crypto.HexToECDSA(privateKeyHex)
	if err != nil {
		fmt.Println(err)
		return err
	}
	fromAddress := crypto.PubkeyToAddress(privateKey.PublicKey)
	transactOpts, err := bind.NewKeyedTransactorWithChainID(privateKey, chainId)
	tx, err := Contract.IncrNumber(transactOpts)
	if err != nil {
		fmt.Println("操作失败：", err)
		return err
	}
	fmt.Println("交易Hash:", tx.Hash().Hex())
	monitor.monitorTransaction(tx.Hash())
	for {
		txResult := <-monitor.ResultHash()
		switch txResult.Status {
		case "pending":
			fmt.Println("交易查询中...", txResult.TxHash)
		case "success":
			fmt.Println("交易成功...", txResult.TxHash)
			//查看Number
			id, err := Contract.GetMyNumber(&bind.CallOpts{
				From:      fromAddress,
				BlockHash: common.HexToHash(txResult.BlockHash),
			})
			if err != nil {
				fmt.Println("GetMyNumber:", err)
			}
			fmt.Println("Id Number:", id)
		case "failed":
			fmt.Println("交易失败...", txResult.TxHash)
		}
	}
	return nil
}

/*
 * 验证归属
 */
func ValidateNumber(client *ethclient.Client, privateKeyHex string, contractAddressHex string, userAddressHex string, id big.Int) (bool, error) {
	contractAddress := common.HexToAddress(contractAddressHex)
	Contract, err := contracts.NewContract(contractAddress, client)
	if err != nil {
		fmt.Println(err)
		return false, err
	}
	privateKey, err := crypto.HexToECDSA(privateKeyHex)
	if err != nil {
		fmt.Println(err)
		return false, err
	}
	userAddress := common.HexToAddress(userAddressHex)
	fromAddress := crypto.PubkeyToAddress(privateKey.PublicKey)
	flag, err := Contract.ValidateNumber(&bind.CallOpts{
		From: fromAddress,
	}, userAddress, &id)
	fmt.Println("是否归属用户：", flag)
	return flag, err
}
