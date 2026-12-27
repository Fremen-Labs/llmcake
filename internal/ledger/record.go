package ledger

// Record is one ledger line. Field order is the JSON order.
type Record struct {
	V             int    `json:"v"`
	ID            string `json:"id"`
	InstallID     string `json:"install_id"`
	Seq           uint64 `json:"seq"`
	CreatedUnixMs int64  `json:"created_unix_ms"`
	Feedback      string `json:"feedback"`
	CakeID        string `json:"cake_id"`
	CakeName      string `json:"cake_name"`
	Size          string `json:"size"`
	CatalogSHA256 string `json:"catalog_sha256"`
	BotID         string `json:"bot_id,omitempty"`
	BotName       string `json:"bot_name,omitempty"`
}

// Scan is a read of the ledger. Invalid lines are counted and not returned.
type Scan struct {
	Records        []Record
	Rejected       int
	SkippedVersion int
}
