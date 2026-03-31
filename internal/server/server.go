package server

import (
	"context"
	"errors"
	"io"
	"log"
	"net"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

// Client
// 接続されたクライアント
type Client struct {
	id     uint64
	hub    *ClientHub
	addr   net.Addr
	conn   net.Conn
	ctx    context.Context
	cancel context.CancelFunc
	once   sync.Once
	send   chan []byte
}

func (c *Client) run() {
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		c.readLoop()
	}()
	go func() {
		defer wg.Done()
		c.writeLoop()
	}()
	wg.Wait()
}

func (c *Client) shutdown() {
	c.once.Do(func() {
		c.hub.unregister <- c
		c.cancel()
		_ = c.conn.Close()
	})
}

// ClientHub はクライアントとの通信を取り持つ
type ClientHub struct {
	clients    map[*Client]any
	register   chan net.Conn
	unregister chan *Client
	broadcast  chan []byte
	ctx        context.Context
	cancel     context.CancelFunc
	nextID     uint64
}

func (h *ClientHub) addClient(conn net.Conn) {
	ctx, cancel := context.WithCancel(h.ctx)
	c := &Client{
		id:     h.nextID,
		hub:    h,
		addr:   conn.RemoteAddr(),
		conn:   conn,
		send:   make(chan []byte), // TODO: 今はサイズ0. 定数か引数に.
		ctx:    ctx,
		cancel: cancel,
		once:   sync.Once{},
	}
	h.nextID++ // 並行実行しない想定なので排他制御しない
	h.clients[c] = struct{}{}
	log.Printf("client %d connected from %s", c.id, c.addr.String())
	go c.run()
}

func (h *ClientHub) removeClient(c *Client) {
	delete(h.clients, c)
}

func (h *ClientHub) broadcastClient(data []byte) {
	for c := range h.clients {
		// 全clientにノンブロッキングで送信
		select {
		case c.send <- data:
		default:
			// chanが詰まったら蹴る
			c.shutdown()
			delete(h.clients, c)
		}
	}
}

func (h *ClientHub) run() {
	for {
		select {
		case <-h.ctx.Done():
			return
		case c := <-h.register:
			h.addClient(c)
		case c := <-h.unregister:
			log.Printf("client %d disconnected", c.id)
			h.removeClient(c)
			// if len(h.clients) == 0 {
			// 	log.Println("all clients disconnected")
			// 	return
			// }
		case data, ok := <-h.broadcast:
			if !ok {
				// broadcastチャネル(=stdin)が閉じられた
				// クライアント向けチャネルも全て閉じる
				for c := range h.clients {
					close(c.send)
				}
				return
			} else {
				h.broadcastClient(data)
			}
		}
	}
}

// readLoop
// conn から読み込んで標準出力に書き込む
func (c *Client) readLoop() {
	defer c.shutdown()

	// Go では Read を select で待てないので別ゴルーチンで読み込んでチャネルに送る
	out := make(chan []byte)
	go func() {
		defer close(out)
		for {
			// ソケットなのでタイムアウト付きで読み込み
			_ = c.conn.SetReadDeadline(time.Now().Add(time.Second * 5))
			buf := make([]byte, 1024)
			rb, err := c.conn.Read(buf)
			if 0 < rb {
				// エラーが起きていても書き込めている (0 < rb) 場合があるのでハンドリングの前にチャネル送信を実行
				select {
				case <-c.ctx.Done():
					return
				case out <- buf[:rb]:
				}
			}
			if err != nil {
				var ne net.Error
				if errors.As(err, &ne) && ne.Temporary() {
					// 一時的なエラーはリトライ
					time.Sleep(100 * time.Millisecond)
					continue
				}
				if errors.Is(err, io.EOF) {
					return
				}
				log.Printf("read failed: %v", err)
				return
			}
		}
	}()

	for {
		// ctx.Done() と Read の両方を待つ
		select {
		case <-c.ctx.Done():
			return
		case data, ok := <-out:
			if !ok {
				return
			}
			size := len(data)
			written := 0
			for written < size {
				wb, _ := os.Stdout.Write(data[written:size])
				written += wb
			}
		}
	}
}

// writeLoop
// Client.send チャネルから読み込んで conn に書き込む
func (c *Client) writeLoop() {
	defer c.shutdown()

	for {
		select {
		case <-c.ctx.Done():
			return
		case msg, ok := <-c.send:
			if !ok {
				return
			}
			written, size := 0, len(msg)
			for written < size {
				// ソケットなのでタイムアウト付きで書き込む
				// スループットより即時性を優先するためバッファリングはしない(BufferedWriterを使わない)
				_ = c.conn.SetWriteDeadline(time.Now().Add(time.Second * 5))
				wb, err := c.conn.Write(msg[written:size])
				written += wb
				if err != nil {
					var ne net.Error
					if errors.As(err, &ne) && ne.Temporary() {
						// 一時的なエラーはリトライ
						time.Sleep(100 * time.Millisecond)
						continue
					}
					log.Printf("write failed after %d/%d bytes: %w", written, size, err)
					return
				}
			}
		}
	}
}

func runAcceptLoop(listener net.Listener, connCh chan net.Conn) (err error) {
	var conn net.Conn
	for {
		conn, err = listener.Accept()

		// 終了
		if errors.Is(err, net.ErrClosed) {
			return
		}

		// 一時的なエラーリトライ
		var ne net.Error
		if errors.As(err, &ne) && ne.Temporary() {
			continue
		}

		if err != nil {
			log.Println(err)
			return
		}

		connCh <- conn
	}
}

func runStdinLoop(out chan []byte) {
	defer close(out)
	buf := make([]byte, 1024)
	for {
		rb, err := os.Stdin.Read(buf)
		if errors.Is(err, io.EOF) {
			return
		}
		out <- buf[:rb]
	}
}

func Run(network string, address string) (err error) {
	log.Printf("start server on %s %s", network, address)

	switch network {
	case "tcp", "tcp4", "tcp6", "unix", "unixpacket":
	}

	listener, err := net.Listen(network, address)
	if err != nil {
		return
	}
	log.Println("listening on", listener.Addr().String())

	// Hubの作成と起動
	hub := &ClientHub{
		clients:    make(map[*Client]any),
		register:   make(chan net.Conn),
		unregister: make(chan *Client),
		broadcast:  make(chan []byte),
		nextID:     1,
	}
	hub.ctx, hub.cancel = context.WithCancel(context.Background())

	var wg sync.WaitGroup
	wg.Add(1)
	// Hubの起動
	// 終了条件:
	//   - close(hub.broadcast)
	//   - hub.cancel()
	go func() {
		defer wg.Done()
		hub.run()
	}()

	connCh := make(chan net.Conn)
	wg.Add(1)
	// 接続受付ループの起動
	// 終了条件:
	//   - listener.Close()
	//   - acceptで致命的なエラー
	go func() {
		defer wg.Done()
		defer close(connCh)
		err = runAcceptLoop(listener, connCh)
		if err != nil {
			log.Println(err)
		}
	}()

	// 標準入力を読み込んでHubに送るループの起動
	// Hubは受信データを全Clientにブロードキャストする
	// 終了条件:
	//   - stdin の EOF
	// stdin はクローズできずReadを中断できないので明示的に終了を待たない
	stdinCh := make(chan struct{})
	go func() {
		defer close(stdinCh)
		runStdinLoop(hub.broadcast)
	}()

	// シグナル受信の準備
	sigCh := make(chan os.Signal)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

LOOP:
	for {
		select {
		case <-stdinCh:
			break LOOP
		case conn, ok := <-connCh:
			if !ok {
				// AcceptLoopが終了した
				break LOOP
			}
			// 新規接続
			hub.register <- conn
		case <-sigCh:
			break LOOP
		}
	}

	hub.cancel()

	err = listener.Close()
	if err != nil {
		return err
	}

	wg.Wait()

	return
}
