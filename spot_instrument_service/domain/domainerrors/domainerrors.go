package domainerrors

import "errors"

var UUIDParsingError error = errors.New("could not parse UUID")
var NotImplemented error = errors.New("not implemented")
var UserServiceError error = errors.New("userservice returned with error")
var DBError error = errors.New("error during database operation")
