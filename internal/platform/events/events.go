package events

import (
	ledgerv1 "github.com/luke-h1/ledger/gen/go/ledger/v1"
	"google.golang.org/protobuf/encoding/protojson"
)

const Topic = "ledger.events"

func Encode(env *ledgerv1.EventEnvelope) ([]byte, error) {
	return protojson.MarshalOptions{UseProtoNames: true}.Marshal(env)
}

func Decode(raw []byte) (*ledgerv1.EventEnvelope, error) {
	env := &ledgerv1.EventEnvelope{}
	err := protojson.UnmarshalOptions{DiscardUnknown: true}.Unmarshal(raw, env)
	return env, err
}
