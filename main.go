package main

import (
	myEth "GoEthTask1/eth"
	"fmt"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/joho/godotenv"
	"math/big"
	"os"
)

func main() {
	godotenv.Load(".env")
	infuraKey := os.Getenv("InfuraKey")
	url := "https://sepolia.infura.io/v3/" + infuraKey
	client, err := ethclient.Dial(url)
	if err != nil {
		fmt.Println("链接远程节点失败：", err)
		return
	}
	defer client.Close()
	//myEth.GetBlockSimpleInfo(client, big.NewInt(9292210))
	monitor := myEth.NewTransactionMonitor(client)
	monitor.Start()
	privateKeyHex := os.Getenv("Pk6")
	//toAddressHex := "0x8cEB1d7A63fdD03e4FF6980556E5f34e146400a9"
	//测试ETH发送
	//myEth.SendTransfer(client, "", privateKeyHex, toAddressHex, "0.1", monitor)
	//测试ERC20代币
	//SuntokenAddressHex := "0xc7218177d3Ad806c1710EA6DfF5201eC9934BC77"
	//myEth.SendTransfer(client, SuntokenAddressHex, privateKeyHex, toAddressHex, "100", monitor)
	customizeContractHex := "0xd8b032ab074cde9c53c5de92c84a8c26b256223c"
	myEth.IncrNumber(client, privateKeyHex, customizeContractHex, monitor)
	myEth.ValidateNumber(client, privateKeyHex, customizeContractHex, "0x8977792D4D95601cf49824E2c09f29d43F27b8A1", *big.NewInt(1))
}
