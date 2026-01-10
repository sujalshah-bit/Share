package protocol

import (
	"bufio"
	"encoding/json"
)

func EncodeEnvelope(env Envelope) ([]byte, error) {
	return json.Marshal(env)
}

func DecodeEnvelope(data []byte) (Envelope, error) {
	var env Envelope
	err := json.Unmarshal(data, &env)
	return env, err
}

func DecodePayload[T any](env Envelope) (T, error) {
	var v T
	err := json.Unmarshal(env.Payload, &v)
	return v, err
}

func ReadEnvelope(scanner *bufio.Scanner) (Envelope, error) {
	if !scanner.Scan() {
		return Envelope{}, scanner.Err()
	}
	return DecodeEnvelope(scanner.Bytes())
}

func WriteEnvelope(w *bufio.Writer, typ string, payload any) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	env := Envelope{
		Version: 1,
		Type:    typ,
		Payload: data,
	}

	wire, err := json.Marshal(env)
	if err != nil {
		return err
	}

	if _, err := w.Write(append(wire, '\n')); err != nil {
		return err
	}
	return w.Flush()
}

func NewEnvelope(version int, typ string, payload []byte) Envelope {
	return Envelope{
		Version: version,
		Type:    typ,
		Payload: payload,
	}
}
