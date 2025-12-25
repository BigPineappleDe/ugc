package main

import (
	"fmt"
	"log"
	"os"
	"ugc/api/internal/command"
	"ugc/api/internal/pkg/cache"
	"ugc/api/internal/pkg/config"
	"ugc/api/internal/pkg/db"
	"ugc/api/internal/pkg/template"

	"github.com/spf13/cobra"
)

/**
 *
 *  User: xuqing
 *  Date: 2025/8/13 10:26
 *  Email: 544730126@qq.com
 *  Project: api
 *  Action: 生成代码
 *
 */

var RootCmd = &cobra.Command{
	//Use:   "cli",
	Short: "命令行工具",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("请使用 --help 查看命令列表.")
	},
}

func main() {
	if err := db.InitMySQL(config.GetConfig().MySQL); err != nil {
		log.Fatalf("failed to init mysql: %v", err)
	}
	defer db.CloseAll()

	if err := cache.InitRedis(config.GetConfig().Redis); err != nil {
		log.Fatalf("failed to init redis: %v", err)
	}
	defer cache.CloseAll()

	if err := RootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func init() {
	RootCmd.AddCommand(template.RepositoryCmd)
	RootCmd.AddCommand(template.MVCCmd)
	RootCmd.AddCommand(command.ReloadQuestionCMD)
}
