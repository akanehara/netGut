package client

import (
	"fmt"
	"github.com/akanehara/ngut/internal/iox"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func Run(network string, address string, bufferSize int, delayTime time.Duration) (err error) {
	conn, err := net.Dial(network, address)
	if err != nil {
		log.Fatal(err)
	}

	defer conn.Close()

	// 送受信ループを起動
	sendCh := iox.GoReadWriteLoop(bufferSize, delayTime, os.Stdin, conn)
	recvCh := iox.GoReadWriteLoop(bufferSize, delayTime, conn, os.Stdout)

	// シグナル受信の準備
	sigCh := make(chan os.Signal)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	// 送受信ループの終了・シグナル受信を待つ
	select {
	case err = <-sendCh:
	case err = <-recvCh:
	case sig := <-sigCh:
		return fmt.Errorf("signal %s received", sig)
	}

	return
}
