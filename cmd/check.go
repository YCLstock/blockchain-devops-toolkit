package cmd

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"

	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/spf13/cobra"
)

var chain string // 用來儲存用戶傳入的 chain 參數

// checkCmd represents the check command
var checkCmd = &cobra.Command{
	Use:   "check",
	Short: "Checks the health of a specified blockchain node",
	Long:  `Checks the connection and gets the latest block number for a specified blockchain (private, sepolia, bitcoin, arbitrum).`,
	RunE: func(cmd *cobra.Command, args []string) error {
		// 根據用戶傳入的 --chain 旗標，來決定要執行哪個檢查
		switch chain {
		case "private":
			return checkPrivateGeth()
		case "sepolia":
			return checkSepolia()
		case "bitcoin":
			return checkBitcoin()
		case "arbitrum":
			return checkArbitrum()
		default:
			return fmt.Errorf("無效的鏈名稱！請使用 'private', 'sepolia', 'bitcoin', 或 'arbitrum'")
		}
	},
}

func init() {
	rootCmd.AddCommand(checkCmd)
	checkCmd.Flags().StringVarP(&chain, "chain", "c", "", "The blockchain to check (private, sepolia, bitcoin, arbitrum)")
	checkCmd.MarkFlagRequired("chain")
}

// --- 以下是各個鏈的檢查邏輯 ---

func checkPrivateGeth() error {
	fmt.Println("--- Checking Private Ethereum Node (Geth on AWS) ---")
	rpcURL := os.Getenv("PRIVATE_GETH_URL")
	if rpcURL == "" {
		return fmt.Errorf("❌ 環境變數 PRIVATE_GETH_URL 未設定")
	}

	client, err := ethclient.Dial(rpcURL)
	if err != nil {
		return fmt.Errorf("❌ Geth 連線失敗: %v", err)
	}
	blockNumber, err := client.BlockNumber(context.Background())
	if err != nil {
		return fmt.Errorf("❌ Geth 獲取區塊高度失敗: %v", err)
	}
	fmt.Printf("🎉 連線成功！您的私有鏈區塊高度: %d\n", blockNumber)
	return nil
}

func checkSepolia() error {
	fmt.Println("--- Checking Ethereum Sepolia Testnet (Alchemy) ---")
	rpcURL := os.Getenv("ALCHEMY_SEPOLIA_URL")
	if rpcURL == "" {
		return fmt.Errorf("❌ 環境變數 ALCHEMY_SEPOLIA_URL 未設定")
	}

	client, err := ethclient.Dial(rpcURL)
	if err != nil {
		return fmt.Errorf("❌ Sepolia 連線失敗: %v", err)
	}
	blockNumber, err := client.BlockNumber(context.Background())
	if err != nil {
		return fmt.Errorf("❌ Sepolia 獲取區塊高度失敗: %v", err)
	}
	fmt.Printf("🎉 連線成功！Sepolia 區塊高度: %d\n", blockNumber)
	return nil
}

func checkBitcoin() error {
	fmt.Println("--- Checking Bitcoin Testnet (Alchemy) ---")
	rpcURL := os.Getenv("ALCHEMY_BITCOIN_URL")
	if rpcURL == "" {
		return fmt.Errorf("❌ 環境變數 ALCHEMY_BITCOIN_URL 未設定")
	}

	requestBody, _ := json.Marshal(map[string]interface{}{"jsonrpc": "2.0", "id": 1, "method": "getblockcount", "params": []interface{}{}})
	resp, err := http.Post(rpcURL, "application/json", bytes.NewBuffer(requestBody))
	if err != nil {
		return fmt.Errorf("❌ Bitcoin RPC 請求失敗: %v", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	var result map[string]interface{}
	json.Unmarshal(body, &result)

	blockCount := result["result"]
	fmt.Printf("🎉 連線成功！Bitcoin 測試網區塊數量: %v\n", blockCount)
	return nil
}

func checkArbitrum() error {
	fmt.Println("--- Checking Arbitrum Sepolia Testnet (Alchemy) ---")
	rpcURL := os.Getenv("ALCHEMY_ARBITRUM_URL")
	if rpcURL == "" {
		return fmt.Errorf("❌ 環境變數 ALCHEMY_ARBITRUM_URL 未設定")
	}

	client, err := ethclient.Dial(rpcURL)
	if err != nil {
		return fmt.Errorf("❌ Arbitrum 連線失敗: %v", err)
	}
	blockNumber, err := client.BlockNumber(context.Background())
	if err != nil {
		return fmt.Errorf("❌ Arbitrum 獲取區塊高度失敗: %v", err)
	}
	fmt.Printf("🎉 連線成功！Arbitrum Sepolia 區塊高度: %d\n", blockNumber)
	return nil
}
