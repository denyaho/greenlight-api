package models

import (
	"time"
	"math"
	"fmt"
	"encoding/json/v2"
	"encoding/json/jsontext"
)

type Runtime time.Duration

var RuntimeMarshaler = json.MarshalToFunc(
	func(enc *jsontext.Encoder, v Runtime) error {
		mins := math.Round(time.Duration(v).Minutes())
		token := jsontext.String(fmt.Sprintf("%d mins", int(mins)))
		return enc.WriteToken(token)
	},
)