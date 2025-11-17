package main

import (
	"context"
	"fmt"
	"os"

	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/rpc"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		fmt.Println(".env file not found, relying on environment variables")
	}

	wallet, err := solana.WalletFromPrivateKeyBase58(os.Getenv("PK"))
	if err != nil {
		fmt.Println("Error creating wallet:", err)
		return
	}
	fmt.Println(wallet.PublicKey())
	client := rpc.New("https://restless-alpha-mansion.solana-devnet.quiknode.pro/" + os.Getenv("NODE_ID"))

	b, err := client.GetBalance(context.Background(), wallet.PublicKey(), rpc.CommitmentFinalized)
	if err != nil {
		fmt.Println("Error fetching block:", err)
		return
	}
	fmt.Println(b)

}
