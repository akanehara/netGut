# netGut

## 動機

Go を学ぶたたき台として Netcat のようなものを書いてみる。Gut は腸。コマンド名は `ngut`。

## 方針

なるべく標準・準標準ライブラリだけで解決する。

コマンドライン引数の仕様などは無理に似せない。

並行処理とI/Oの扱いに慣れることを目標とするため --listen モードは同時接続に対応する。

## 参考にしたもの

* Goチュートリアル
  * [公式チュートリアル](https://go.dev/doc/tutorial/)

* Go標準ライブラリ
  * [ドキュメント](https://pkg.go.dev/std@go1.22.2)
  * [ソースコード](https://github.com/golang/go/tree/master/src)

* Goに入ってGoに従うためのガイド
  * [Goの初心者が見ると幸せになれる場所 - Qiita](https://qiita.com/tenntenn/items/0e33a4959250d1a55045)
  * [プログラミング言語Go完全入門](https://docs.google.com/presentation/d/1RVx8oeIMAWxbB7ZP2IcgZXnbZokjCmTUca-AbIpORGk/)
  * [Go Code Review Comments](https://go.dev/wiki/CodeReviewComments)
  * [Go Codereview Comments(日本語)](https://knsh14.github.io/translations/go-codereview-comments/)

* Netcat実装
  * [nc (OpenBSD)](https://github.com/openbsd/src/blob/master/usr.bin/nc/netcat.c)
  * [ncat (nmap)](https://github.com/nmap/nmap/tree/master/ncat)

## TODO

- [ ] プロジェクト構造についてお作法がいまいちつかめないまま書きはじめてしまったので再検討
- [ ] テスト書く
- [ ] UDP対応（のためにもう一段抽象化する必要がありそう）
- [ ] Goのチャネルの状態別挙動を把握して活用すればもっと簡単になるのではないかと疑っている
