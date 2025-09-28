package utils

import (
	"math/big"
)

func UnitToWei(amount string) (*big.Int, error) {
	wei := new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil)
	amountBigInt, _ := new(big.Float).SetString(amount)
	amountFloat := new(big.Float).Mul(amountBigInt, new(big.Float).SetInt(wei))
	result := new(big.Int)
	amountFloat.Int(result)
	return result, nil
}

func WeiToEth(value *big.Int) string {
	valueFloat := new(big.Float).SetInt(value)
	wei := new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil)
	result := new(big.Float).Quo(valueFloat, new(big.Float).SetInt(wei))
	return result.String()
}
