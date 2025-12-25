package presentation

import (
	"encoding/binary"
	"errors"
	"io"

	"wow-service/pkg/protocol"
)

var (
	ErrInvalidMessageType = errors.New("invalid message type")
	ErrInvalidMessageSize = errors.New("invalid message size")
	ErrReadFailed         = errors.New("failed to read message")
)

type Protocol struct{}

func NewProtocol() *Protocol {
	return &Protocol{}
}

func (p *Protocol) WriteChallenge(w io.Writer, challenge [32]byte, difficulty uint8, timestamp int64) error {
	msg := protocol.ChallengeMessage{
		Type:       protocol.MsgTypeChallenge,
		Challenge:  challenge,
		Difficulty: difficulty,
		Timestamp:  timestamp,
		Nonce:      0,
	}

	return p.writeChallengeMessage(w, &msg)
}

func (p *Protocol) ReadChallenge(r io.Reader) (*protocol.ChallengeMessage, error) {
	var msg protocol.ChallengeMessage

	if err := binary.Read(r, binary.BigEndian, &msg.Type); err != nil {
		return nil, ErrReadFailed
	}

	if msg.Type != protocol.MsgTypeChallenge {
		return nil, ErrInvalidMessageType
	}

	if _, err := io.ReadFull(r, msg.Challenge[:]); err != nil {
		return nil, ErrReadFailed
	}

	if err := binary.Read(r, binary.BigEndian, &msg.Difficulty); err != nil {
		return nil, ErrReadFailed
	}

	if err := binary.Read(r, binary.BigEndian, &msg.Timestamp); err != nil {
		return nil, ErrReadFailed
	}

	if err := binary.Read(r, binary.BigEndian, &msg.Nonce); err != nil {
		return nil, ErrReadFailed
	}

	return &msg, nil
}

func (p *Protocol) WriteSolution(w io.Writer, challenge [32]byte, nonce uint64, hash [32]byte) error {
	msg := protocol.SolutionMessage{
		Type:      protocol.MsgTypeSolution,
		Challenge: challenge,
		Nonce:     nonce,
		Hash:      hash,
	}

	return p.writeSolutionMessage(w, &msg)
}

func (p *Protocol) ReadSolution(r io.Reader) (*protocol.SolutionMessage, error) {
	var msg protocol.SolutionMessage

	if err := binary.Read(r, binary.BigEndian, &msg.Type); err != nil {
		return nil, ErrReadFailed
	}

	if msg.Type != protocol.MsgTypeSolution {
		return nil, ErrInvalidMessageType
	}

	if _, err := io.ReadFull(r, msg.Challenge[:]); err != nil {
		return nil, ErrReadFailed
	}

	if err := binary.Read(r, binary.BigEndian, &msg.Nonce); err != nil {
		return nil, ErrReadFailed
	}

	if _, err := io.ReadFull(r, msg.Hash[:]); err != nil {
		return nil, ErrReadFailed
	}

	return &msg, nil
}

func (p *Protocol) WriteQuote(w io.Writer, quote string) error {
	quoteBytes := []byte(quote)
	msg := protocol.QuoteMessage{
		Type:   protocol.MsgTypeQuote,
		Length: uint32(len(quoteBytes)),
		Quote:  quoteBytes,
	}

	return p.writeQuoteMessage(w, &msg)
}

func (p *Protocol) ReadQuote(r io.Reader) (*protocol.QuoteMessage, error) {
	var msg protocol.QuoteMessage

	if err := binary.Read(r, binary.BigEndian, &msg.Type); err != nil {
		return nil, ErrReadFailed
	}

	if msg.Type != protocol.MsgTypeQuote {
		return nil, ErrInvalidMessageType
	}

	if err := binary.Read(r, binary.BigEndian, &msg.Length); err != nil {
		return nil, ErrReadFailed
	}

	// Prevent DoS by limiting quote size
	if msg.Length > 10*1024*1024 {
		return nil, ErrInvalidMessageSize
	}

	msg.Quote = make([]byte, msg.Length)
	if _, err := io.ReadFull(r, msg.Quote); err != nil {
		return nil, ErrReadFailed
	}

	return &msg, nil
}

func (p *Protocol) WriteError(w io.Writer, code uint8, message string) error {
	msgBytes := []byte(message)
	msg := protocol.ErrorMessage{
		Type:    protocol.MsgTypeError,
		Code:    code,
		Length:  uint32(len(msgBytes)),
		Message: msgBytes,
	}

	return p.writeErrorMessage(w, &msg)
}

func (p *Protocol) ReadError(r io.Reader) (*protocol.ErrorMessage, error) {
	var msg protocol.ErrorMessage

	if err := binary.Read(r, binary.BigEndian, &msg.Type); err != nil {
		return nil, ErrReadFailed
	}

	if msg.Type != protocol.MsgTypeError {
		return nil, ErrInvalidMessageType
	}

	if err := binary.Read(r, binary.BigEndian, &msg.Code); err != nil {
		return nil, ErrReadFailed
	}

	if err := binary.Read(r, binary.BigEndian, &msg.Length); err != nil {
		return nil, ErrReadFailed
	}

	// Prevent DoS by limiting error message size
	if msg.Length > 10*1024*1024 {
		return nil, ErrInvalidMessageSize
	}

	msg.Message = make([]byte, msg.Length)
	if _, err := io.ReadFull(r, msg.Message); err != nil {
		return nil, ErrReadFailed
	}

	return &msg, nil
}

func (p *Protocol) writeChallengeMessage(w io.Writer, msg *protocol.ChallengeMessage) error {
	if err := binary.Write(w, binary.BigEndian, msg.Type); err != nil {
		return err
	}
	if _, err := w.Write(msg.Challenge[:]); err != nil {
		return err
	}
	if err := binary.Write(w, binary.BigEndian, msg.Difficulty); err != nil {
		return err
	}
	if err := binary.Write(w, binary.BigEndian, msg.Timestamp); err != nil {
		return err
	}
	if err := binary.Write(w, binary.BigEndian, msg.Nonce); err != nil {
		return err
	}
	return nil
}

func (p *Protocol) writeSolutionMessage(w io.Writer, msg *protocol.SolutionMessage) error {
	if err := binary.Write(w, binary.BigEndian, msg.Type); err != nil {
		return err
	}
	if _, err := w.Write(msg.Challenge[:]); err != nil {
		return err
	}
	if err := binary.Write(w, binary.BigEndian, msg.Nonce); err != nil {
		return err
	}
	if _, err := w.Write(msg.Hash[:]); err != nil {
		return err
	}
	return nil
}

func (p *Protocol) writeQuoteMessage(w io.Writer, msg *protocol.QuoteMessage) error {
	if err := binary.Write(w, binary.BigEndian, msg.Type); err != nil {
		return err
	}
	if err := binary.Write(w, binary.BigEndian, msg.Length); err != nil {
		return err
	}
	if _, err := w.Write(msg.Quote); err != nil {
		return err
	}
	return nil
}

func (p *Protocol) writeErrorMessage(w io.Writer, msg *protocol.ErrorMessage) error {
	if err := binary.Write(w, binary.BigEndian, msg.Type); err != nil {
		return err
	}
	if err := binary.Write(w, binary.BigEndian, msg.Code); err != nil {
		return err
	}
	if err := binary.Write(w, binary.BigEndian, msg.Length); err != nil {
		return err
	}
	if _, err := w.Write(msg.Message); err != nil {
		return err
	}
	return nil
}

