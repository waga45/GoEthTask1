package eth

import (
	"context"
	"fmt"
	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
	"time"
)

type TransactionMonitor struct {
	client     *ethclient.Client
	txHashChan chan common.Hash
	resultHash chan *TxResult
	ctx        context.Context
	cancel     context.CancelFunc
}

type TxResult struct {
	Status    string
	TxHash    string
	BlockHash string
	Error     error
}

func NewTransactionMonitor(client *ethclient.Client) *TransactionMonitor {
	context, cancel := context.WithCancel(context.Background())
	return &TransactionMonitor{
		client:     client,
		txHashChan: make(chan common.Hash, 100),
		resultHash: make(chan *TxResult, 100),
		ctx:        context,
		cancel:     cancel,
	}
}
func (t *TransactionMonitor) Start() {
	go t.monitorLoop()
}
func (t *TransactionMonitor) monitorLoop() {
	for {
		select {
		case <-t.ctx.Done():
			fmt.Println("monitorLoop exit")
			return
		case txHash := <-t.txHashChan:
			go t.monitorTransaction(txHash)
		}
	}
}

func (t *TransactionMonitor) monitorTransaction(txHash common.Hash) {
	fmt.Println("监听交易状态 ", txHash.Hex())

	checkInterval := 5 * time.Second
	timeOut := 15 * time.Minute
	timeOutChan := time.After(timeOut)
	ticker := time.NewTicker(checkInterval)
	defer ticker.Stop()
	t.resultHash <- &TxResult{
		Status: "pending",
		TxHash: txHash.Hex(),
	}
	for {
		select {
		case <-t.ctx.Done():
			return
		case <-timeOutChan:
			t.resultHash <- &TxResult{
				Status: "monitor timeout",
				TxHash: txHash.Hex(),
			}
		case <-ticker.C:
			receipt, err := t.client.TransactionReceipt(t.ctx, txHash)

			if err != nil {
				if err == ethereum.NotFound {
					continue
				}
				t.resultHash <- &TxResult{
					TxHash: txHash.Hex(),
					Status: "failed",
					Error:  err,
				}
				return
			}
			status := "success"
			if receipt.Status == 0 {
				status = "failed"
			}
			t.resultHash <- &TxResult{
				TxHash:    txHash.Hex(),
				Status:    status,
				BlockHash: receipt.BlockHash.Hex(),
				Error:     nil,
			}
			return
		}
	}
}

func (t *TransactionMonitor) ResultHash() <-chan *TxResult {
	return t.resultHash
}

func (t *TransactionMonitor) Stop() {
	t.cancel()
	close(t.txHashChan)
	close(t.resultHash)
}
