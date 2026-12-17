package cmd

import (
	"github.com/h3poteto/fluentd-sidecar-injector/cmd/controller"
	"github.com/h3poteto/fluentd-sidecar-injector/cmd/dev"
	"github.com/spf13/cobra"
)

// RootCmd は、すべてのサブコマンドの親になるコマンド。
// & は、作成した cobra.Command 構造体のアドレスを取得する。
var RootCmd = &cobra.Command{
	// コマンド名とヘルプに表示する短い説明。
	Use:   "fluentd-sidecar-injector",
	Short: "fluentd-sidecar-injector is a webhook server to inject fluentd sidecar",

	// main() でエラーを表示するので、Cobra では表示しない。
	SilenceErrors: true,
	// エラー時にコマンドの使い方を自動表示しない。
	SilenceUsage: true,
}

// init は main.goのmain() より先に Go が自動で呼び出す。(Goには、main() 関数を実行する前に、各パッケージの init() 関数を自動で実行する仕組みがあるので)
func init() {
	// ここでは引数がないため、初期化用の関数は登録されない。
	cobra.OnInitialize()

	// webhook や version などをサブコマンドとして登録する。
	RootCmd.AddCommand(
		webhookCmd(),
		versionCmd(),
		controller.ControllerCmd(),
		dev.DevCmd(),
	)
}
