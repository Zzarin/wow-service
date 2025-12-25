package protocol

const (
	MsgTypeChallenge = 0x01
	MsgTypeSolution  = 0x02
	MsgTypeQuote     = 0x03
	MsgTypeError     = 0x04
)

type ChallengeMessage struct {
	Type       uint8
	Challenge  [32]byte
	Difficulty uint8
	Timestamp  int64
	Nonce      uint64 // Reserved, always 0 in challenge
}

type SolutionMessage struct {
	Type      uint8
	Challenge [32]byte
	Nonce     uint64
	Hash      [32]byte
}

type QuoteMessage struct {
	Type   uint8
	Length uint32
	Quote  []byte
}

type ErrorMessage struct {
	Type    uint8
	Code    uint8
	Length  uint32
	Message []byte
}

