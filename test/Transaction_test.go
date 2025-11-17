package test

import (
	"context"
	"fmt"
	"os"
	"testing"

	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/programs/system"
	"github.com/gagliardetto/solana-go/rpc"
	confirm "github.com/gagliardetto/solana-go/rpc/sendAndConfirmTransaction"
	"github.com/gagliardetto/solana-go/rpc/ws"
	"github.com/joho/godotenv"
)

func TestTransaction(t *testing.T) {
	if err := godotenv.Load("../.env"); err != nil {
		fmt.Println(".env file not found, relying on environment variables")
	}

	wallet, err := solana.WalletFromPrivateKeyBase58(os.Getenv("PK"))
	if err != nil {
		fmt.Println("Error creating wallet:", err)
		return
	}
	fmt.Println(wallet.PublicKey())
	client := rpc.New("https://restless-alpha-mansion.solana-devnet.quiknode.pro/" + os.Getenv("NODE_ID"))
	wsclient, err := ws.Connect(context.Background(), "wss://restless-alpha-mansion.solana-devnet.quiknode.pro/"+os.Getenv("NODE_ID"))
	if err != nil {
		t.Fatal(err)
	}

	blockhash, err := client.GetLatestBlockhash(context.Background(), rpc.CommitmentFinalized)
	if err != nil {
		fmt.Println("Error getting recent blockhash:", err)
		return
	}
	fmt.Println("Recent Blockhash:", blockhash.Value.Blockhash)

	// 查询余额
	out, err := client.GetBalance(context.Background(), wallet.PublicKey(), rpc.CommitmentFinalized)
	if err != nil {
		fmt.Println("Airdrop error:", err)
		return
	}
	fmt.Println(out.Value)

	// 转账
	to, err := solana.PublicKeyFromBase58("4cSdnbQH6g7hbPQ8NkrtxEfuDj7AJXqarjK3S1WhRpmn")
	if err != nil {
		fmt.Println("PublicKeyFromBase58 error:", err)
		return
	}
	fmt.Println("To PublicKey:", to)

	// 创建交易
	tx, err := solana.NewTransaction(
		[]solana.Instruction{
			system.NewTransferInstruction(100000000, wallet.PublicKey(), to).Build(),
		},
		blockhash.Value.Blockhash,
		solana.TransactionPayer(wallet.PublicKey()),
	)
	if err != nil {
		fmt.Println("NewTransaction error:", err)
		return
	}

	// 签名交易
	_, err = tx.Sign(func(key solana.PublicKey) *solana.PrivateKey {
		if key == wallet.PublicKey() {
			return &wallet.PrivateKey
		}
		return nil
	})
	if err != nil {
		fmt.Println("Sign error:", err)
		return
	}

	// 发送交易
	//txHash, err := client.SendTransaction(context.Background(), tx)
	//if err != nil {
	//	fmt.Println("SendTransaction error:", err)
	//	return
	//}
	//fmt.Println("Transaction Hash:", txHash.String())

	txHash, err := confirm.SendAndConfirmTransaction(context.Background(), client, wsclient, tx)
	if err != nil {
		fmt.Println("SendAndConfirmTransaction error:", err)
		return
	}
	fmt.Println("Transaction Hash:", txHash.String())

}
