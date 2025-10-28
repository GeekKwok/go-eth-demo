package main

import (
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
	token "github.com/geekkwok/go-eth-demo/contracts/token"
	"log"
)

func main() {
	client, err := ethclient.Dial("https://sepolia.infura.io/v3/<your sepolia api key>")
	if err != nil {
		log.Fatal(err)
	}

	tokenAddress := common.HexToAddress("0x563ef57ca2eC90badFACd88138Ca1CdF5E80c969")
	instance, err := token.NewToken(tokenAddress, client)
	if err != nil {
		log.Fatal(err)
	}
	address := common.HexToAddress("0xb98fe9655aaA20b0F953f81E6e5fD7399165941A")
	_, err = instance.BalanceOf(&bind.CallOpts{}, address)
	if err != nil {
		log.Fatal(err)
	}
	// name, err := instance.(&bind.CallOpts{})

}
