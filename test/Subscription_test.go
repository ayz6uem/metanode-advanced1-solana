package test

import (
	"context"
	"fmt"
	"os"
	"testing"

	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/rpc"
	"github.com/gagliardetto/solana-go/rpc/ws"
	"github.com/joho/godotenv"
)

func TestAccountSubscription(t *testing.T) {
	if err := godotenv.Load("../.env"); err != nil {
		fmt.Println(".env file not found, relying on environment variables")
	}

	wallet, err := solana.WalletFromPrivateKeyBase58(os.Getenv("PK"))
	if err != nil {
		fmt.Println("Error creating wallet:", err)
		return
	}
	fmt.Println(wallet.PublicKey())
	wsClient, err := ws.Connect(context.Background(), "wss://restless-alpha-mansion.solana-devnet.quiknode.pro/"+os.Getenv("NODE_ID"))
	if err != nil {
		t.Fatal(err)
	}
	sub, err := wsClient.AccountSubscribe(wallet.PublicKey(), rpc.CommitmentFinalized)
	if err != nil {
		t.Fatal(err)
	}
	fmt.Println("Subscribed to account:", wallet.PublicKey())
	defer sub.Unsubscribe()

	for {
		accountUpdate, err := sub.Recv(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		fmt.Printf("Account update: %+v\n", accountUpdate)
	}

}
