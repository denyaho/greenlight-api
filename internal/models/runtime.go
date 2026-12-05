package models

import (
	"time"
	"math"
	"fmt"
	"encoding/json/v2"
	"encoding/json/jsontext"
	"errors"
	"strings"
)

type Runtime time.Duration

var RuntimeMarshaler = json.MarshalToFunc(
	func(enc *jsontext.Encoder, v Runtime) error {
		mins := math.Round(time.Duration(v).Minutes())
		token := jsontext.String(fmt.Sprintf("%d mins", int(mins)))
		return enc.WriteToken(token)
	},
)

var RuntimeUnMarshaler = json.UnmarshalFromFunc(
	func(doc *jsontext.Decoder, v *Runtime) error {
		token, err := doc.ReadToken()
		if err != nil {
			return err
		}
		if token.Kind() != jsontext.KindString || !strings.HasSuffix(token.String(), "m") {
			return errors.New("invalid runtime value")
		}

		mins, err := time.ParseDuration(token.String())
		if err != nil {
			return errors.New("invalid runtime value")
		}
		*v = Runtime(mins)
		return nil

	},
)
