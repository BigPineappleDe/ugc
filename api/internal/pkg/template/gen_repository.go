package template

import (
	"fmt"
	"html/template"
	"log"
	"os"
	"strings"
	"time"
	"ugc/api/internal/pkg/config"
	"ugc/api/internal/pkg/db"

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

// RepositoryInfo 模版参数
type RepositoryInfo struct {
	Datetime  string
	AppName   string
	DbName    string
	TableName string
	Columns   []ColumnInfo
}

type column struct {
	Field   string  `db:"Field"`
	Type    string  `db:"Type"`
	Null    string  `db:"Null"`
	Key     string  `db:"Key"`
	Default *string `db:"Default"`
	Extra   string  `db:"Extra"`
	Comment string  `db:"Comment"`
}

type ColumnInfo struct {
	FieldName string
	FieldType string
	DBName    string
	JSONName  string
	Comment   string
}

// genRepository 生成Repository
func genRepository(pool, tableName string) {
	//定义要生成的数据
	repoInfo := RepositoryInfo{
		Datetime:  time.Now().Format("2006-01-02 15:04:05"),
		AppName:   config.GetConfig().Server.Name,
		DbName:    pool,
		TableName: tableName,
		Columns:   make([]ColumnInfo, 0),
	}

	//连上数据库，找一下这张数据表
	conn := db.GetDB(pool)
	var columns []column
	if err := conn.Select(&columns, "SELECT COLUMN_NAME as `Field`, COLUMN_TYPE as `Type`, IS_NULLABLE as `Null`, COLUMN_KEY as `Key`, COLUMN_DEFAULT as `Default`, EXTRA as Extra, COLUMN_COMMENT as `Comment` FROM INFORMATION_SCHEMA.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ?", pool, tableName); err != nil {
		fmt.Println("查询表结构失败:", err)
		return
	}
	for _, c := range columns {
		fieldName := toCamelCaseWithOptions(c.Field, true)
		fieldType := sqlTypeToGoType(c.Type, c.Null == "YES")
		//主键
		otherStr := c.Comment
		repoInfo.Columns = append(repoInfo.Columns, ColumnInfo{
			FieldName: fieldName,
			FieldType: fieldType,
			DBName:    c.Field,
			JSONName:  c.Field,
			Comment:   otherStr,
		})
	}
	// 创建模版函数映射
	funcMap := template.FuncMap{
		"toCamelCaseWithOptions": toCamelCaseWithOptions,
	}

	//判断接口文件是否存在，不存在才生成
	if _, err := os.Stat(fmt.Sprintf("internal/repository/%s_repository.go", strings.ToLower(repoInfo.TableName))); os.IsNotExist(err) {
		// 加载接口模版
		interfaceTmpl, err := template.New("repository.go.tmpl").Funcs(funcMap).ParseFiles("template/repository/repository.go.tmpl")
		if err != nil {
			log.Fatal(err)
		}
		// 生成接口文件
		interfaceFile, err := os.Create(fmt.Sprintf("internal/repository/%s_repository.go", strings.ToLower(repoInfo.TableName)))
		if err != nil {
			log.Fatal(err)
		}
		defer interfaceFile.Close()

		if err := interfaceTmpl.Execute(interfaceFile, repoInfo); err != nil {
			log.Fatal(err)
		}
	} else {
		// 文件存在，则跳过生成
		log.Println("Repository 接口文件已存在，跳过生成！")
	}

	//判断实现文件是否存在，不存在才生成
	if _, err := os.Stat(fmt.Sprintf("internal/repository/%s_repository_impl.go", strings.ToLower(repoInfo.TableName))); os.IsNotExist(err) {
		// 加载实现模板
		implTmpl, err := template.New("repository_impl.go.tmpl").Funcs(funcMap).ParseFiles("template/repository/repository_impl.go.tmpl")
		if err != nil {
			log.Fatal(err)
		}
		// 生成实现文件
		implFile, err := os.Create(fmt.Sprintf("internal/repository/%s_repository_impl.go", strings.ToLower(repoInfo.TableName)))
		if err != nil {
			log.Fatal(err)
		}
		defer implFile.Close()

		if err := implTmpl.Execute(implFile, repoInfo); err != nil {
			log.Fatal(err)
		}
	} else {
		log.Println("Repository 实现文件已存在，跳过生成！")
	}

	log.Println("Repository 文件生成成功！")
}

var (
	pool      string
	tableName string
)

var RepositoryCmd = &cobra.Command{
	Use:   "gen:repository",
	Short: "生成Repository",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Printf("开始为数据库连接池 %s 中的表 %s 生成 repository 代码...\n", pool, tableName)
		genRepository(pool, tableName)
	},
}

func init() {
	// 为 repositoryCmd 定义标志
	RepositoryCmd.Flags().StringVarP(&pool, "pool", "d", "", "数据池名称 (例如：master)")
	RepositoryCmd.Flags().StringVarP(&tableName, "tablename", "t", "", "表名称 (例如：ugc_user)")

	// 设置标志为必需
	RepositoryCmd.MarkFlagRequired("pool")
	RepositoryCmd.MarkFlagRequired("tablename")
}
