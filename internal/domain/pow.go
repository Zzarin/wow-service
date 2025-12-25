package domain

// Solution represents a POW solution
type Solution struct {
	Challenge []byte
	Nonce     uint64
	Hash      []byte
}


