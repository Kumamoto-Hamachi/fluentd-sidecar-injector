package main

import (
	"fmt"
	"os"

	"github.com/h3poteto/fluentd-sidecar-injector/cmd"
)

func main() {
	// 引数に応じてコマンドを実行し、エラーが返ったら表示して異常終了する。
	if err := cmd.RootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(-1)
	}
}
