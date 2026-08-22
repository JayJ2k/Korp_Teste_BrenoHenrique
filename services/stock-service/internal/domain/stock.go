package domain

type StockCommitItemInput struct {
	ProductID string
	Quantity  int
}

type CommitStockInput struct {
	OperationID string
	Items       []StockCommitItemInput
}

type CommitStockResult struct {
	OperationID      string `json:"operationId"`
	AlreadyProcessed bool   `json:"alreadyProcessed"`
}
