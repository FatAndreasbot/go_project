package domainerrors

import "errors"

var UUIDParsingError error = errors.New("could not parse UUID")
