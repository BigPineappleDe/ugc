package template

import (
	"html/template"
	"log"
	"os"
	"path/filepath"
	"strings"
	"unicode"
)

/**
 *
 *  User: xuqing
 *  Date: 2025/8/17 00:49
 *  Email: 544730126@qq.com
 *  Project: api
 *  Action:
 *
 */

// toCamelCaseWithOptions 将下划线命名法（snake_case）字符串转换为驼峰命名法
// firstUpper 为 true 则生成大驼峰（CamelCase），为 false 则生成小驼峰（camelCase）
func toCamelCaseWithOptions(s string, firstUpper bool) string {
	if s == "" {
		return ""
	}
	var builder strings.Builder
	// 如果首字母需要大写
	if firstUpper {
		builder.WriteRune(unicode.ToUpper(rune(s[0])))
	} else {
		// 否则，首字母小写
		builder.WriteRune(unicode.ToLower(rune(s[0])))
	}
	// 遍历字符串
	for i := 1; i < len(s); i++ {
		if s[i] == '_' {
			if i+1 < len(s) && s[i+1] != '_' {
				// 将下划线后的第一个字符转为大写
				builder.WriteRune(unicode.ToUpper(rune(s[i+1])))
				i++ // 跳过下一个字符
			}
		} else {
			builder.WriteRune(rune(s[i]))
		}
	}
	return builder.String()
}

// SQL类型转换为Go类型
func sqlTypeToGoType(sqlType string, isNullable bool) string {
	sqlType = strings.ToLower(sqlType)

	// 如果是可空类型，使用 database/sql 提供的 Null 类型
	if isNullable {
		switch {
		case strings.Contains(sqlType, "bigint"):
			return "sql.NullInt64"
		case strings.Contains(sqlType, "int"), strings.Contains(sqlType, "tinyint(1)"):
			return "sql.NullInt32" // 尽管 tinyint(1) 是 bool，但 sql 没有 NullBool
		case strings.Contains(sqlType, "float"), strings.Contains(sqlType, "double"), strings.Contains(sqlType, "decimal"):
			return "sql.NullFloat64"
		case strings.Contains(sqlType, "varchar"), strings.Contains(sqlType, "char"), strings.Contains(sqlType, "text"), strings.Contains(sqlType, "blob"):
			return "sql.NullString"
		case strings.Contains(sqlType, "datetime"), strings.Contains(sqlType, "timestamp"):
			return "sql.NullTime"
		default:
			return "sql.NullString"
		}
	}
	// 如果不可空，则返回基本类型
	switch {
	case strings.Contains(sqlType, "bigint"):
		if strings.Contains(sqlType, "unsigned") {
			return "uint64"
		}
		return "int64"
	case strings.Contains(sqlType, "int"):
		if strings.Contains(sqlType, "unsigned") {
			return "uint"
		}
		return "int"
	case strings.Contains(sqlType, "tinyint(1)"):
		return "bool"
	case strings.Contains(sqlType, "float"), strings.Contains(sqlType, "double"), strings.Contains(sqlType, "decimal"):
		return "float64"
	case strings.Contains(sqlType, "blob"):
		return "[]byte"
	case strings.Contains(sqlType, "varchar"), strings.Contains(sqlType, "char"), strings.Contains(sqlType, "text"):
		return "string"
	case strings.Contains(sqlType, "datetime"), strings.Contains(sqlType, "timestamp"):
		return "time.Time"
	default:
		return "string"
	}
}

func genFileIfNotExists[T any](info T, toPath string, tmplPath string, funcMap template.FuncMap) {
	//判断dto文件是否存在，不存在才生成
	if _, err := os.Stat(toPath); os.IsNotExist(err) {
		// 加载生成模板
		tmpl, err := template.New(filepath.Base(tmplPath)).Funcs(funcMap).ParseFiles(tmplPath)
		if err != nil {
			log.Fatal(err)
		}
		toFile, err := os.Create(toPath)
		if err != nil {
			log.Fatal(err)
		}
		defer toFile.Close()
		if err := tmpl.Execute(toFile, info); err != nil {
			log.Fatal(err)
		}
		log.Printf("%s 文件生成成功！", toPath)
	} else {
		log.Printf("%s 文件已存在，跳过生成！", toPath)
	}
}
