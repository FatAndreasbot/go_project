package domainerrors

import "errors"

var UUIDParsingError error = errors.New("could not parse UUID")
var NotImplemented error = errors.New("not implemented")
