package main

import (
	"flag"
	"log"

	"github.com/akanehara/ngut/internal/client"
	"github.com/akanehara/ngut/internal/netx"
	"github.com/akanehara/ngut/internal/server"
)

const BufferSize = 16_384

// FIXME: UDPにも対応させたい
// ストリーム(TCP,Socket)とデータグラム(UDP)で手順そのものが異なるので、透過的に扱えるようにする工夫が必要

func main() {
	var isListen bool
	var network, address string
	var err error

	flag.BoolVar(&isListen, "listen", false, "Listen mode")
	flag.Parse()

	network, address, err = netx.DialParamFromArgs(flag.Args())
	if err != nil {
		log.Fatal(err)
	}

	if isListen {
		err = server.Run(network, address)
	} else {
		err = client.Run(network, address, BufferSize, 0)
	}
	if err != nil {
		log.Fatal(err)
	}
}
