package template

import (
	"fmt"
	"html/template"
	"strings"
	"time"
	"ugc/api/internal/pkg/config"

	"github.com/spf13/cobra"
)

/**
 *
 *  User: xuqing
 *  Date: 2025/8/13 10:07
 *  Email: 544730126@qq.com
 *  Project: api
 *  Action: 生成模版
 *
 */

// MVCInfo 模版参数
type MVCInfo struct {
	Datetime  string
	AppName   string
	ModelName string
	TableName string
}

// genMVC 生成Repository
func genMVC(model, tableName string) {
	mvcInfo := MVCInfo{
		Datetime:  time.Now().Format("2006-01-02 15:04:05"),
		AppName:   config.GetConfig().Server.Name,
		ModelName: model,
		TableName: toCamelCaseWithOptions(tableName, true),
	}
	// 创建模版函数映射
	funcMap := template.FuncMap{
		"toCamelCaseWithOptions": toCamelCaseWithOptions,
	}
	//判断dto文件是否存在，不存在才生成
	genFileIfNotExists[MVCInfo](mvcInfo, fmt.Sprintf("internal/dto/%s.go", strings.ToLower(mvcInfo.ModelName)), "template/dto/dto.go.tmpl", funcMap)

	//判断handler文件是否存在，不存在才生成
	genFileIfNotExists[MVCInfo](mvcInfo, fmt.Sprintf("internal/handler/%s.go", strings.ToLower(mvcInfo.ModelName)), "template/handler/handler.go.tmpl", funcMap)

	//判断service文件是否存在，不存在才生成
	genFileIfNotExists[MVCInfo](mvcInfo, fmt.Sprintf("internal/service/%s.go", strings.ToLower(mvcInfo.ModelName)), "template/service/service.go.tmpl", funcMap)
}

var (
	model string
)

var MVCCmd = &cobra.Command{
	Use:   "gen:mvc",
	Short: "生成MVC",
	Run: func(cmd *cobra.Command, args []string) {
		genMVC(model, tableName)
	},
}

func init() {
	// 为 MVCCmd 定义标志
	MVCCmd.Flags().StringVarP(&model, "model", "d", "", "模型名(例如：User)")
	MVCCmd.Flags().StringVarP(&tableName, "tablename", "t", "", "数据表名(例如:ugc_user)")

	// 设置标志为必需
	MVCCmd.MarkFlagRequired("model")
	MVCCmd.MarkFlagRequired("tablename")
}
