package iox

import (
	"io"
	"time"
)

func GoReadWriteLoop(bufferSize int, delayTime time.Duration, r io.Reader, w io.Writer) (errCh chan error) {
	errCh = make(chan error)
	go func() {
		defer close(errCh)
		buff := make([]byte, bufferSize)
		for {
			if err := ReadAndWrite(buff, r, w); err != nil {
				errCh <- err
				return
			}
			if 0 < delayTime {
				time.Sleep(delayTime)
			}
		}
	}()
	return
}

func ReadAndWrite(buff []byte, r io.Reader, w io.Writer) (err error) {
	rb, err := r.Read(buff)
	if 0 < rb {
		// err != nil でも 0 < rb の場合がありえるのでエラー処理の前に Write を実行
		err = WriteAll(buff[:rb], w)
	}
	return
}

func WriteAll(buff []byte, w io.Writer) error {
	written := 0
	size := len(buff)
	for written < size {
		wb, err := w.Write(buff[written:size])
		written += wb
		if err != nil {
			return err
		}
	}
	return nil
}
