package repository

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
	"ugc/api/internal/pkg/cache"

	"ugc/api/internal/dto"
	"ugc/api/internal/pkg/db"
	"ugc/api/internal/pkg/tables"
	"ugc/api/internal/pkg/utils"

	"github.com/jmoiron/sqlx"
)

type ugcQuestionsRepository struct {
	db        *sqlx.DB
	tx        *sqlx.Tx
	tableName string
}

func NewUgcQuestionsRepository() UgcQuestionsRepository {
	return &ugcQuestionsRepository{
		db:        db.GetDB("ugc"),
		tableName: tables.UgcQuestions,
	}
}

func NewUgcQuestionsRepositoryWithTx(tx *sqlx.Tx) UgcQuestionsRepository {
	return &ugcQuestionsRepository{
		tx:        tx,
		tableName: tables.UgcQuestions,
	}
}

// 辅助方法：获取当前的数据库执行器（支持事务）
func (u *ugcQuestionsRepository) getExecutor() sqlx.Ext {
	if u.tx != nil {
		return u.tx
	}
	return u.db
}

func (u *ugcQuestionsRepository) Add(params *UgcQuestions) error {
	query := fmt.Sprintf("INSERT INTO %s (title,banner,zip_content, content, author_id, draft, created_at, updated_at) VALUES (?, ?,?, ?, ?, ?, ?, ?)", u.tableName)
	result, err := u.getExecutor().Exec(query, params.Title, params.Banner, params.ZipContent, params.Content, params.AuthorId, params.Draft, params.CreatedAt, params.UpdatedAt)
	if err != nil {
		return err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	params.QuestionId = id
	go func() {
		data, _ := utils.StructToMap(params)
		for k, v := range data {
			cache.GetRedis("article").HSet(fmt.Sprintf("ugc:article:%d", params.QuestionId), k, v)
		}
	}()
	return nil
}

func (u *ugcQuestionsRepository) Edit(params *UgcQuestions) error {
	// 修正：UPDATE 操作通常不通过 LastInsertId 获取 ID
	query := fmt.Sprintf("UPDATE %s SET title = ?,banner = ?,zip_content = ?, author_id = ?, content = ?, draft = ?, updated_at = ? WHERE question_id = ?", u.tableName)
	_, err := u.getExecutor().Exec(query, params.Title, params.Banner, params.ZipContent, params.AuthorId, params.Content, params.Draft, params.UpdatedAt, params.QuestionId)
	if err != nil {
		go func() {
			data, _ := utils.StructToMap(params)
			for k, v := range data {
				cache.GetRedis("article").HSet(fmt.Sprintf("ugc:article:%d", params.QuestionId), k, v)
			}
		}()
	}
	return err
}

func (u *ugcQuestionsRepository) Get(questionId int64, isGetContent bool) (*UgcQuestions, error) {
	/*// 先找缓存
	all, _ := cache.GetRedis("article").HGetAll(fmt.Sprintf("ugc:article:%d", questionId))
	if len(all) > 0 {
		question, err := utils.MapToStruct[UgcQuestions](all)
		if err != nil {
			return nil, err
		}
		return &question, nil
	}*/
	fieldList := []string{
		"question_id",
		"title",
		"banner",
		"zip_content",
		"author_id",
		"answer_count",
		"like_count",
		"view_count",
		"recommend",
		"recommend_cat",
		"status",
		"report_count",
		"hidden",
		"auditor_id",
		"draft",
		"deleted",
		"deleted_at",
		"created_at",
		"updated_at",
	}
	if isGetContent {
		fieldList = []string{
			"content",
		}
	}
	fieldStr := strings.Join(fieldList, ",")
	query := fmt.Sprintf("SELECT %s FROM %s WHERE question_id = ?", fieldStr, u.tableName)
	var question UgcQuestions
	if err := u.db.Get(&question, query, questionId); err != nil {
		return nil, err
	}
	return &question, nil
}

func (u *ugcQuestionsRepository) List(input *dto.QuestionGetListRequest, orderByStr string, page, pageSize int, userId int64) (*[]UgcQuestions, *int, error) {
	fieldList := []string{
		"question_id",
		"title",
		"banner",
		"zip_content",
		//"content",
		"author_id",
		"answer_count",
		"like_count",
		"view_count",
		"recommend",
		"recommend_cat",
		"status",
		"report_count",
		"hidden",
		"auditor_id",
		"draft",
		"deleted",
		"deleted_at",
		"created_at",
		"updated_at",
	}
	var fieldStr string
	for _, field := range fieldList {
		fieldStr += fmt.Sprintf("t1.%s,", field)
	}
	fieldStr = strings.TrimRight(fieldStr, ",")

	var args []interface{}
	queryStr := fmt.Sprintf("SELECT %s FROM %s as t1 ", fieldStr, u.tableName)
	if input.CategoryId > 0 {
		queryStr += fmt.Sprintf(" LEFT JOIN %s as t2 on t1.question_id = t2.question_id WHERE t2.question_id is not null AND t2.category_id = ?", tables.UgcQuestionCategories)
		args = append(args, input.CategoryId)
	} else if input.CategoryName != "" {
		queryCategory := fmt.Sprintf("SELECT category_id FROM %s WHERE category_name = ?", tables.UgcCategories)
		queryStr += fmt.Sprintf(" LEFT JOIN %s as t2 on t1.question_id = t2.question_id WHERE t2.question_id is not null AND t2.category_id in (%s)", tables.UgcQuestionCategories, queryCategory)
		args = append(args, input.CategoryName)
	} else {
		queryStr += " WHERE 1 "
	}
	//要推荐
	if input.Recommend > 0 {
		queryStr += " AND t1.recommend = ? "
		args = append(args, 1)
	}
	if input.RecommendCat > 0 {
		queryStr += " AND t1.recommend_cat = ? "
		args = append(args, 1)
	}
	if input.Content != "" {
		query1 := " (t1.title like ? or t1.content like ?) "
		query2 := " t1.author_id in (select user_id from " + tables.UgcUser + " where username like ?) "
		args = append(args, "%"+input.Content+"%", "%"+input.Content+"%", "%"+input.Content+"%")

		if input.ContentType != "" && input.ContentType != "all" {
			if input.ContentType == "article" {
				queryStr += " AND " + query1
			} else {
				queryStr += " AND " + query2
			}
		} else {
			queryStr += fmt.Sprintf(" AND (%s or %s )", query1, query2)
		}
	}

	if input.ReleaseDate != "" && input.ReleaseDate != "any" {
		//input.ReleaseDate = 24h=1天 7d=7天 30d=30天 1y=1年
		queryStr += " AND t1.created_at >= ? "
		if input.ReleaseDate == "24h" {
			args = append(args, time.Now().Add(-time.Hour))
		}
		if input.ReleaseDate == "7d" {
			args = append(args, time.Now().Add(-time.Hour*24*7))
		}
		if input.ReleaseDate == "30d" {
			args = append(args, time.Now().Add(-time.Hour*24*30))
		}
		if input.ReleaseDate == "1y" {
			args = append(args, time.Now().Add(-time.Hour*24*365))
		}
	}
	queryStr += " AND t1.status = ?  AND t1.draft = ? "
	if input.IsDraft == 0 {
		if input.IsAdmin != 1 {
			// 审核通过，非删除
			args = append(args, 1)
		} else {
			// 根据当时的审核选择
			args = append(args, input.Status)
		}
		// 非草稿
		args = append(args, 0)
	} else {
		// 没审核的
		args = append(args, 0)
		// 草稿
		if userId == 0 {
			return nil, nil, nil
		}
		queryStr += " AND t1.author_id = ? "
		args = append(args, 1, userId)
	}
	queryStr += " AND t1.deleted = ? AND t1.hidden = ?"
	args = append(args, 0, 0)
	if userId > 0 {
		queryStr += fmt.Sprintf(" AND t1.question_id not in (select business_id from %s where business_type = 'questions' and user_id = ?) ", tables.UgcHidden)
		args = append(args, userId)
	}

	queryCountStr := queryStr
	if orderByStr != "" {
		queryStr += fmt.Sprintf(" ORDER BY t1.%s ", orderByStr)
	}
	queryStr += fmt.Sprintf(" LIMIT %d, %d ", (page-1)*pageSize, pageSize)
	var list []UgcQuestions
	if err := u.db.Select(&list, queryStr, args...); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil, nil
		}
		return nil, nil, err
	}

	// 查询总数
	var count int
	queryStr = fmt.Sprintf("SELECT count(*) FROM (%s) as t", queryCountStr)
	if err := u.db.Get(&count, queryStr, args...); err != nil {
		return nil, nil, err
	}
	// 输出结果
	return &list, &count, nil
}

func (u *ugcQuestionsRepository) Events(evenType string, userId int64, page, pageSize int) (*[]QuestionEvents, error) {
	var subQueries []string
	if evenType == "event" || evenType == "collect" {
		subQueries = append(subQueries, fmt.Sprintf("SELECT created_at, question_id, 'collection' as type FROM %s WHERE user_id = %d", tables.UgcQuestionCollection, userId))
	}
	if evenType == "event" {
		subQueries = append(subQueries, fmt.Sprintf("SELECT created_at, question_id, 'answers' as type FROM %s WHERE author_id = %d AND status = 1", tables.UgcAnswers, userId))
	}
	if evenType == "event" || evenType == "post" {
		subQueries = append(subQueries, fmt.Sprintf("SELECT created_at, question_id, 'post' as type FROM %s WHERE author_id = %d AND status = 1", u.tableName, userId))
	}

	if len(subQueries) == 0 {
		return nil, nil
	}

	// 优化点：先 UNION 再 JOIN，避免大表直接关联
	unionStr := strings.Join(subQueries, " UNION ALL ")
	finalQuery := fmt.Sprintf(`
		SELECT t1.*, t2.title, t2.zip_content as content,t2.banner 
		FROM (%s) as t1 
		INNER JOIN %s as t2 ON t1.question_id = t2.question_id 
		WHERE t2.status = 1 and t2.hidden = 0 and t2.deleted = 0
		ORDER BY t1.created_at DESC 
		LIMIT %d, %d`, unionStr, u.tableName, (page-1)*pageSize, pageSize)

	var events []QuestionEvents
	if err := u.db.Select(&events, finalQuery); err != nil {
		return nil, err
	}
	return &events, nil
}

func (u *ugcQuestionsRepository) GetTopicArticleList(tagId int64, orderStr string, page, pageSize int) (*[]UgcQuestions, error) {
	queryStr := fmt.Sprintf(`
		SELECT t1.* FROM %s as t1 
		INNER JOIN %s as t2 ON t1.question_id = t2.question_id 
		WHERE t2.tag_id = ? AND t1.status = 1 AND t1.deleted = 0 
		ORDER BY %s LIMIT ?, ?`, u.tableName, tables.UgcQuestionTags, orderStr)

	var list []UgcQuestions
	if err := u.db.Select(&list, queryStr, tagId, (page-1)*pageSize, pageSize); err != nil {
		return nil, err
	}
	return &list, nil
}

func (u *ugcQuestionsRepository) UpdateViewCount(questionId int64) error {
	queryStr := fmt.Sprintf("UPDATE %s SET view_count = view_count + 1 WHERE question_id = ?", u.tableName)
	_, err := u.db.Exec(queryStr, questionId)
	return err
}

func (u *ugcQuestionsRepository) ReviewArticle(questionId int64, status int) error {
	queryStr := fmt.Sprintf("UPDATE %s SET status = ? , updated_at = ? WHERE question_id = ?", u.tableName)
	_, err := u.db.Exec(queryStr, status, time.Now().Unix(), questionId)
	return err
}

func (u *ugcQuestionsRepository) UpdateStatus(questionId int64, status int) error {
	queryStr := fmt.Sprintf("UPDATE %s SET status = ?, updated_at = ? WHERE question_id = ?", u.tableName)
	_, err := u.getExecutor().Exec(queryStr, status, time.Now().Unix(), questionId)
	return err
}

func (u *ugcQuestionsRepository) AdminGetList(search string, status, hidden, timeSort, reportCount, page, pageSize int) ([]*UgcQuestions, *int, error) {
	var args []interface{}
	whereStr := " WHERE deleted = 0 AND hidden = ? "
	args = append(args, hidden)

	if status >= 0 {
		whereStr += " AND status = ? "
		args = append(args, status)
	}
	if search != "" {
		whereStr += " AND (title LIKE ? OR content LIKE ?) "
		s := "%" + search + "%"
		args = append(args, s, s)
	}

	// 1. 查总数
	var count int
	countSQL := fmt.Sprintf("SELECT COUNT(*) FROM %s %s", u.tableName, whereStr)
	if err := u.db.Get(&count, countSQL, args...); err != nil {
		return nil, nil, err
	}

	// 2. 查列表
	sort1 := utils.Ternary(timeSort == 1, "created_at DESC", "created_at ASC").(string)
	sort2 := utils.Ternary(reportCount == 1, "report_count DESC", "report_count ASC").(string)

	fieldList := []string{
		"question_id",
		"title",
		"banner",
		"zip_content",
		//"content",
		"author_id",
		"answer_count",
		"like_count",
		"view_count",
		"recommend",
		"recommend_cat",
		"status",
		"report_count",
		"hidden",
		"auditor_id",
		"draft",
		"deleted",
		"deleted_at",
		"created_at",
		"updated_at",
	}
	fieldStr := strings.Join(fieldList, ", ")

	listSQL := fmt.Sprintf("SELECT %s FROM %s %s ORDER BY %s, %s LIMIT ?, ?", fieldStr, u.tableName, whereStr, sort1, sort2)
	args = append(args, (page-1)*pageSize, pageSize)

	var list []*UgcQuestions
	if err := u.db.Select(&list, listSQL, args...); err != nil {
		return nil, nil, err
	}

	return list, &count, nil
}

func (u *ugcQuestionsRepository) EditAdminStatus(questionId int64, statusFieldAndValue string) error {
	// 警告：此方法存在 SQL 注入风险，statusFieldAndValue 应由程序控制而非外部输入
	queryStr := fmt.Sprintf("UPDATE `%s` SET %s WHERE question_id = ?", u.tableName, statusFieldAndValue)
	_, err := u.getExecutor().Exec(queryStr, questionId)
	return err
}

func (u *ugcQuestionsRepository) EditAdminAuditor(questionId int64, auditorId int64) error {
	queryStr := fmt.Sprintf("UPDATE %s SET auditor_id = ? WHERE question_id = ?", u.tableName)
	_, err := u.db.Exec(queryStr, auditorId, questionId)
	return err
}
