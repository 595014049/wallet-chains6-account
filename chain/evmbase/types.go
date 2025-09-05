package evmbase

// 判断是否为 ETH 转账
func IsEthTransfer(tx *Eip1559DynamicFeeTx) bool {
	// 检查合约地址是否为空或零地址
	if tx.ContractAddress == "" || tx.ContractAddress == "0xeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee" {
		return true
	}
	return false
}

type Eip1559DynamicFeeTx struct {
	ChainId     string `json:"chain_id"`
	Nonce       uint64 `json:"nonce"`
	FromAddress string `json:"from_address"`
	ToAddress   string `json:"to_address"`
	GasLimit    uint64 `json:"gas_limit"`
	Gas         uint64 `json:"Gas"`

	MaxFeePerGas         string `json:"max_fee_per_gas"`
	MaxPriorityFeePerGas string `json:"max_priority_fee_per_gas"`
	// eth/erc20 amount
	Amount string `json:"amount"`
	// erc20 erc721 erc1155 contract_address
	ContractAddress string `json:"contract_address"`

	Signature string `json:"signature,omitempty"`
}
