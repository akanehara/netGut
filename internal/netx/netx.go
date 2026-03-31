package netx

import "errors"

func DialParamFromArgs(args []string) (network string, address string, err error) {
	switch len(args) {
	case 1:
		network = "tcp"
		address = args[0]
	case 2:
		network = args[0]
		address = args[1]
	default:
		err = errors.New("<network> <address> required")
	}
	return
}
