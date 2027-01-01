package schema

type BatchType string

const (
	NO_BATCH  BatchType = "NO_BATCH"
	WEEKLY    BatchType = "WEEKLY"
	MONTHLY   BatchType = "MONTHLY"
	QUARTERLY BatchType = "QUARTERLY"
)
