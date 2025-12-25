package command

import (
	"fmt"
	"ugc/api/internal/pkg/cache"
	"ugc/api/internal/pkg/db"
	"ugc/api/internal/pkg/tables"
	"ugc/api/internal/pkg/utils"
	"ugc/api/internal/repository"

	"github.com/spf13/cobra"
)

/**
 *
 *  User: xuqing
 *  Date: 2025/12/20 22:14
 *  Email: 544730126@qq.com
 *  Project: api
 *  Action: 重制数据
 *
 */

var ReloadQuestionCMD = &cobra.Command{
	Use:   "reload:question",
	Short: "重制问题数据",
	Run: func(cmd *cobra.Command, args []string) {
		runReloadQuestionCMD()
	},
}

func runReloadQuestionCMD() {
	conn := db.GetDB("ugc")
	tableName := tables.UgcQuestions
	var list []repository.UgcQuestions
	err := conn.Select(&list, fmt.Sprintf("SELECT * from %s where 1", tableName))
	if err != nil {
		fmt.Println(err)
		return
	}

	for _, question := range list {
		/*if question.Content == "" {
			continue
		}
		imgSrc, _ := utils.ExtractImgSrc(question.Content)
		sliceContent := utils.SliceString(utils.StripHTMLTags(question.Content), 300)
		if _, err := conn.Exec(fmt.Sprintf("update %s set zip_content = ?, banner = ? where question_id = ?", tableName), sliceContent, imgSrc, question.QuestionId); err != nil {
			fmt.Println(err)
		}*/
		//把数据存到缓存里面去
		data, _ := utils.StructToMap(question)
		for k, v := range data {
			cache.GetRedis("article").HSet(fmt.Sprintf("ugc:article:%d", question.QuestionId), k, v)
		}
	}
}
